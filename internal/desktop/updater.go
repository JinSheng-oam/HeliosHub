package desktop

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/JinSheng-oam/HeliosHub/internal/model"
	"golang.org/x/sys/windows/registry"
)

const internetSettingsRegPath = `Software\Microsoft\Windows\CurrentVersion\Internet Settings`

// ReadWindowsSystemProxy returns the active system proxy URL (env vars first, then Windows IE/system settings).
func ReadWindowsSystemProxy() string {
	for _, key := range []string{"HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy", "ALL_PROXY", "all_proxy"} {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" {
			return normalizeProxyURL(v)
		}
	}
	k, err := registry.OpenKey(registry.CURRENT_USER, internetSettingsRegPath, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()

	enabled, _, err := k.GetIntegerValue("ProxyEnable")
	if err != nil || enabled == 0 {
		return ""
	}
	server, _, err := k.GetStringValue("ProxyServer")
	if err != nil {
		return ""
	}
	return ParseWindowsProxyServer(server)
}

// ParseWindowsProxyServer parses either "127.0.0.1:7897" or "http=127.0.0.1:7897;https=127.0.0.1:7897".
func ParseWindowsProxyServer(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if !strings.Contains(raw, "=") {
		return normalizeProxyURL(raw)
	}
	var httpsVal, httpVal string
	for _, part := range strings.Split(raw, ";") {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) != 2 {
			continue
		}
		k := strings.ToLower(strings.TrimSpace(kv[0]))
		v := strings.TrimSpace(kv[1])
		switch k {
		case "https":
			httpsVal = v
		case "http":
			httpVal = v
		}
	}
	if httpsVal != "" {
		return normalizeProxyURL(httpsVal)
	}
	if httpVal != "" {
		return normalizeProxyURL(httpVal)
	}
	return ""
}

func normalizeProxyURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if !strings.Contains(raw, "://") {
		return "http://" + raw
	}
	return raw
}

// ResolveEffectiveProxy returns the proxy URL string that will be used ("" means direct).
func ResolveEffectiveProxy(mode, customURL string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "direct":
		return "", nil
	case "custom":
		u := normalizeProxyURL(customURL)
		if u == "" {
			return "", fmt.Errorf("请输入有效的自定义代理地址，例如 http://127.0.0.1:7897")
		}
		parsed, err := url.Parse(u)
		if err != nil || parsed.Host == "" {
			return "", fmt.Errorf("自定义代理地址格式无效：%s", customURL)
		}
		return u, nil
	default: // "system"
		return ReadWindowsSystemProxy(), nil
	}
}

// BuildHTTPClient creates an HTTP client configured with system, direct, or custom proxy.
func BuildHTTPClient(proxyMode, customProxy string, timeout time.Duration) (*http.Client, string, error) {
	effective, err := ResolveEffectiveProxy(proxyMode, customProxy)
	if err != nil {
		return nil, "", err
	}
	tr := &http.Transport{}
	if effective != "" {
		proxyURL, err := url.Parse(effective)
		if err != nil {
			return nil, "", err
		}
		tr.Proxy = http.ProxyURL(proxyURL)
	} else {
		tr.Proxy = nil
	}
	return &http.Client{Transport: tr, Timeout: timeout}, effective, nil
}

// CompareSemver returns 1 if a > b, -1 if a < b, 0 if equal.
func CompareSemver(a, b string) int {
	pa := parseSemverParts(a)
	pb := parseSemverParts(b)
	for i := 0; i < 3; i++ {
		if pa[i] > pb[i] {
			return 1
		}
		if pa[i] < pb[i] {
			return -1
		}
	}
	return 0
}

func parseSemverParts(v string) [3]int {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(strings.ToLower(v), "v")
	if idx := strings.IndexAny(v, "-+"); idx >= 0 {
		v = v[:idx]
	}
	var out [3]int
	parts := strings.Split(v, ".")
	for i := 0; i < 3 && i < len(parts); i++ {
		n, _ := strconv.Atoi(strings.TrimSpace(parts[i]))
		out[i] = n
	}
	return out
}

type githubAsset struct {
	Name               string `json:"name"`
	Size               int64  `json:"size"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

func pickBestWindowsAsset(assets []githubAsset) (githubAsset, bool) {
	// Prefer direct .exe asset first.
	for _, a := range assets {
		lower := strings.ToLower(a.Name)
		if strings.HasSuffix(lower, ".exe") && strings.Contains(lower, "helioshub") {
			return a, true
		}
	}
	for _, a := range assets {
		if strings.HasSuffix(strings.ToLower(a.Name), ".exe") {
			return a, true
		}
	}
	// Fallback to .zip package containing Windows binary.
	for _, a := range assets {
		lower := strings.ToLower(a.Name)
		if strings.HasSuffix(lower, ".zip") && (strings.Contains(lower, "win") || strings.Contains(lower, "amd64") || strings.Contains(lower, "helioshub")) {
			return a, true
		}
	}
	return githubAsset{}, false
}

// CheckForUpdatesWithProxy checks GitHub Releases using the configured proxy mode.
func CheckForUpdatesWithProxy(proxyMode, customProxy string) model.UpdateInfo {
	apiURL := fmt.Sprintf("https://api.github.com/repos/%s/%s/releases/latest", RepoOwner, RepoName)
	checkedAt := time.Now().Format("2006-01-02 15:04")
	info := model.UpdateInfo{
		CurrentVersion:  "v" + CurrentVersion,
		LatestVersion:   "v" + CurrentVersion,
		UpdateAvailable: false,
		ReleaseURL:      fmt.Sprintf("https://github.com/%s/%s/releases", RepoOwner, RepoName),
		Summary:         "已是最新版本",
		CheckedAt:       checkedAt,
	}

	client, effectiveProxy, err := BuildHTTPClient(proxyMode, customProxy, 10*time.Second)
	if err != nil {
		info.Summary = err.Error()
		return info
	}
	if effectiveProxy != "" {
		info.ProxyUsed = effectiveProxy
	} else {
		info.ProxyUsed = "直连"
	}

	req, err := http.NewRequest(http.MethodGet, apiURL, nil)
	if err != nil {
		info.Summary = "无法初始化更新检查"
		return info
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "HeliosHub/"+CurrentVersion)

	resp, err := client.Do(req)
	if err != nil {
		info.Summary = fmt.Sprintf("连接 GitHub 失败（%s），可在下方调整代理设置", info.ProxyUsed)
		return info
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		info.Summary = "已是最新版本（暂未发布正式 Release）"
		return info
	}
	if resp.StatusCode != http.StatusOK {
		info.Summary = fmt.Sprintf("更新服务返回 HTTP %d", resp.StatusCode)
		return info
	}

	var payload struct {
		TagName string        `json:"tag_name"`
		HTMLURL string        `json:"html_url"`
		Body    string        `json:"body"`
		Assets  []githubAsset `json:"assets"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		info.Summary = "更新响应格式异常"
		return info
	}

	if payload.TagName != "" {
		info.LatestVersion = payload.TagName
		if payload.HTMLURL != "" {
			info.ReleaseURL = payload.HTMLURL
		}
		info.ReleaseNotes = strings.TrimSpace(payload.Body)
		if asset, ok := pickBestWindowsAsset(payload.Assets); ok {
			info.DownloadURL = asset.BrowserDownloadURL
			info.AssetName = asset.Name
			info.AssetSize = asset.Size
		}
		if CompareSemver(payload.TagName, CurrentVersion) > 0 {
			info.UpdateAvailable = true
			if info.DownloadURL != "" {
				info.Summary = fmt.Sprintf("发现新版本 %s，可立即下载并自动重启安装", payload.TagName)
			} else {
				info.Summary = fmt.Sprintf("发现新版本 %s（未附带可执行文件，请前往 Release 页面查看）", payload.TagName)
			}
		} else {
			info.Summary = "已是最新版本"
		}
	}
	return info
}

// DownloadUpdate downloads the selected release asset to %TEMP%\HeliosHub-update with progress callbacks.
func DownloadUpdate(info model.UpdateInfo, proxyMode, customProxy string, onProgress func(model.UpdateProgress)) (string, error) {
	if strings.TrimSpace(info.DownloadURL) == "" {
		return "", fmt.Errorf("当前版本没有可用的自动更新安装包")
	}
	emit := func(p model.UpdateProgress) {
		if onProgress != nil {
			onProgress(p)
		}
	}

	client, _, err := BuildHTTPClient(proxyMode, customProxy, 0)
	if err != nil {
		emit(model.UpdateProgress{Stage: "error", Message: err.Error()})
		return "", err
	}

	updateDir := filepath.Join(os.TempDir(), "HeliosHub-update")
	if err := os.MkdirAll(updateDir, 0o755); err != nil {
		emit(model.UpdateProgress{Stage: "error", Message: "无法创建临时下载目录"})
		return "", err
	}

	assetName := strings.TrimSpace(info.AssetName)
	if assetName == "" {
		assetName = "HeliosHub-update.exe"
	}
	downloadPath := filepath.Join(updateDir, filepath.Base(assetName))

	req, err := http.NewRequest(http.MethodGet, info.DownloadURL, nil)
	if err != nil {
		emit(model.UpdateProgress{Stage: "error", Message: "无法创建下载请求"})
		return "", err
	}
	req.Header.Set("User-Agent", "HeliosHub/"+CurrentVersion)

	emit(model.UpdateProgress{
		Stage:      "downloading",
		Percent:    0,
		TotalBytes: info.AssetSize,
		Message:    "正在连接下载服务器...",
	})

	resp, err := client.Do(req)
	if err != nil {
		msg := fmt.Sprintf("下载失败：%v", err)
		emit(model.UpdateProgress{Stage: "error", Message: msg})
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		msg := fmt.Sprintf("下载服务返回 HTTP %d", resp.StatusCode)
		emit(model.UpdateProgress{Stage: "error", Message: msg})
		return "", fmt.Errorf("%s", msg)
	}

	total := resp.ContentLength
	if total <= 0 {
		total = info.AssetSize
	}

	out, err := os.Create(downloadPath)
	if err != nil {
		emit(model.UpdateProgress{Stage: "error", Message: "无法写入临时更新文件"})
		return "", err
	}

	buf := make([]byte, 32*1024)
	var downloaded int64
	startTime := time.Now()
	lastEmit := time.Time{}

	for {
		n, rErr := resp.Body.Read(buf)
		if n > 0 {
			if _, wErr := out.Write(buf[:n]); wErr != nil {
				_ = out.Close()
				emit(model.UpdateProgress{Stage: "error", Message: "写入更新文件失败"})
				return "", wErr
			}
			downloaded += int64(n)
			now := time.Now()
			if now.Sub(lastEmit) >= 100*time.Millisecond || rErr == io.EOF {
				elapsed := now.Sub(startTime).Seconds()
				var speed int64
				if elapsed > 0.05 {
					speed = int64(float64(downloaded) / elapsed)
				}
				var pct float64
				if total > 0 {
					pct = float64(downloaded) * 100 / float64(total)
					if pct > 100 {
						pct = 100
					}
				}
				emit(model.UpdateProgress{
					Stage:           "downloading",
					Percent:         pct,
					DownloadedBytes: downloaded,
					TotalBytes:      total,
					SpeedBps:        speed,
					Message:         fmt.Sprintf("正在下载 %s...", info.LatestVersion),
				})
				lastEmit = now
			}
		}
		if rErr == io.EOF {
			break
		}
		if rErr != nil {
			_ = out.Close()
			msg := fmt.Sprintf("下载中断：%v", rErr)
			emit(model.UpdateProgress{Stage: "error", Message: msg})
			return "", rErr
		}
	}
	if err := out.Close(); err != nil {
		emit(model.UpdateProgress{Stage: "error", Message: "保存更新文件失败"})
		return "", err
	}

	finalExe := downloadPath
	if strings.HasSuffix(strings.ToLower(downloadPath), ".zip") {
		emit(model.UpdateProgress{
			Stage:           "extracting",
			Percent:         100,
			DownloadedBytes: downloaded,
			TotalBytes:      total,
			Message:         "正在解压更新包...",
		})
		extracted, err := extractExeFromZip(downloadPath, filepath.Join(updateDir, "HeliosHub-new.exe"))
		if err != nil {
			emit(model.UpdateProgress{Stage: "error", Message: err.Error()})
			return "", err
		}
		finalExe = extracted
		_ = os.Remove(downloadPath)
	}

	if err := validatePEExecutable(finalExe); err != nil {
		emit(model.UpdateProgress{Stage: "error", Message: err.Error()})
		return "", err
	}

	emit(model.UpdateProgress{
		Stage:           "ready",
		Percent:         100,
		DownloadedBytes: downloaded,
		TotalBytes:      total,
		FilePath:        finalExe,
		Message:         fmt.Sprintf("%s 已下载完成，点击「立即重启并安装」完成更新", info.LatestVersion),
	})
	return finalExe, nil
}

func extractExeFromZip(zipPath, destExe string) (string, error) {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return "", fmt.Errorf("解压更新包失败：%w", err)
	}
	defer zr.Close()

	var picked *zip.File
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		lower := strings.ToLower(filepath.Base(f.Name))
		if lower == "helioshub.exe" {
			picked = f
			break
		}
		if picked == nil && strings.HasSuffix(lower, ".exe") {
			picked = f
		}
	}
	if picked == nil {
		return "", fmt.Errorf("更新压缩包中未找到可执行文件 (.exe)")
	}

	rc, err := picked.Open()
	if err != nil {
		return "", fmt.Errorf("读取更新包文件失败：%w", err)
	}
	defer rc.Close()

	out, err := os.Create(destExe)
	if err != nil {
		return "", fmt.Errorf("创建解压目标文件失败：%w", err)
	}
	defer out.Close()

	if _, err := io.Copy(out, rc); err != nil {
		return "", fmt.Errorf("解压可执行文件失败：%w", err)
	}
	return destExe, nil
}

func validatePEExecutable(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("无法校验更新文件：%w", err)
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || st.Size() < 100*1024 {
		return fmt.Errorf("下载的更新文件不完整或过小，已中止安装")
	}
	var magic [2]byte
	if _, err := io.ReadFull(f, magic[:]); err != nil {
		return fmt.Errorf("无法读取更新文件头")
	}
	if magic[0] != 'M' || magic[1] != 'Z' {
		return fmt.Errorf("下载的文件不是有效的 Windows 可执行程序")
	}
	return nil
}

// LaunchUpdaterAndExit spawns a hidden PowerShell helper that waits for this process
// to exit (bounded timeout, zero black window), replaces the running executable,
// relaunches HeliosHub, and cleans up temp files.
func LaunchUpdaterAndExit(downloadedExe string) error {
	if err := validatePEExecutable(downloadedExe); err != nil {
		return err
	}
	currentExe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("无法获取当前程序路径：%w", err)
	}
	currentExe, _ = filepath.Abs(currentExe)
	downloadedExe, _ = filepath.Abs(downloadedExe)

	updateDir := filepath.Join(os.TempDir(), "HeliosHub-update")
	if err := os.MkdirAll(updateDir, 0o755); err != nil {
		return err
	}
	psPath := filepath.Join(updateDir, "apply-update.ps1")

	// UTF-8 with BOM + CRLF, pure ASCII logic so it works on both PS 5.1 and PS 7.
	lines := []string{
		"$ErrorActionPreference = 'SilentlyContinue'",
		"$pidToWait = [int]$args[0]",
		"$src = $args[1]",
		"$dst = $args[2]",
		"for ($i = 0; $i -lt 40; $i++) {",
		"    if (-not (Get-Process -Id $pidToWait -ErrorAction SilentlyContinue)) { break }",
		"    Start-Sleep -Milliseconds 250",
		"}",
		"$copied = $false",
		"for ($i = 0; $i -lt 12; $i++) {",
		"    try {",
		"        Copy-Item -LiteralPath $src -Destination $dst -Force -ErrorAction Stop",
		"        $copied = $true",
		"        break",
		"    } catch {",
		"        Start-Sleep -Milliseconds 400",
		"    }",
		"}",
		"if ($copied -and (Test-Path -LiteralPath $dst)) {",
		"    Start-Process -FilePath $dst -WorkingDirectory (Split-Path -Parent $dst)",
		"}",
		"Remove-Item -LiteralPath $src -Force -ErrorAction SilentlyContinue",
		"Remove-Item -LiteralPath $MyInvocation.MyCommand.Path -Force -ErrorAction SilentlyContinue",
		"",
	}
	scriptBytes := append([]byte{0xEF, 0xBB, 0xBF}, []byte(strings.Join(lines, "\r\n"))...)
	if err := os.WriteFile(psPath, scriptBytes, 0o644); err != nil {
		return fmt.Errorf("无法生成安装脚本：%w", err)
	}

	psExe := "pwsh"
	if _, err := exec.LookPath("pwsh"); err != nil {
		psExe = "powershell"
	}
	// IMPORTANT: Use CREATE_NO_WINDOW ONLY (do NOT combine with DETACHED_PROCESS,
	// which causes Windows Terminal to pop up a visible black console window).
	const (
		createNewProcessGroup = 0x00000200
		createNoWindow        = 0x08000000
	)
	cmd := exec.Command(
		psExe,
		"-NoProfile",
		"-NonInteractive",
		"-WindowStyle", "Hidden",
		"-ExecutionPolicy", "Bypass",
		"-File", psPath,
		strconv.Itoa(os.Getpid()),
		downloadedExe,
		currentExe,
	)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow | createNewProcessGroup,
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("启动更新安装程序失败：%w", err)
	}
	_ = cmd.Process.Release()
	return nil
}
