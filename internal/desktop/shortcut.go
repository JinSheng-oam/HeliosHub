package desktop

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

// SanitizeShortcutName removes characters disallowed in Windows filenames.
func SanitizeShortcutName(name string) string {
	replacer := strings.NewReplacer(
		`\`, "_",
		`/`, "_",
		`:`, "_",
		`*`, "_",
		`?`, "_",
		`"`, "_",
		`<`, "_",
		`>`, "_",
		`|`, "_",
	)
	cleaned := strings.TrimSpace(replacer.Replace(name))
	if cleaned == "" {
		return "Game"
	}
	return cleaned
}

// CreateGameShortcut creates a Windows Desktop .lnk shortcut that launches the given game
// through HeliosHub (applying its HDR, Auto HDR, refresh rate, power plan, and exit rollback).
func CreateGameShortcut(gameID, gameTitle, gameExe string) (string, error) {
	gameID = strings.TrimSpace(gameID)
	if gameID == "" {
		return "", fmt.Errorf("游戏 ID 不能为空")
	}
	selfExe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("无法获取 HeliosHub 路径：%w", err)
	}
	selfExe, _ = filepath.Abs(selfExe)
	selfDir := filepath.Dir(selfExe)

	iconPath := selfExe
	if strings.TrimSpace(gameExe) != "" {
		if st, err := os.Stat(gameExe); err == nil && !st.IsDir() {
			iconPath = gameExe
		}
	}

	// Build a safe PowerShell script using environment variables so Chinese names,
	// spaces, apostrophes, and OneDrive-redirected Desktop folders all work reliably.
	safeTitle := SanitizeShortcutName(gameTitle)
	psScript := `$ErrorActionPreference = 'Stop'; ` +
		`$desktop = [Environment]::GetFolderPath('Desktop'); ` +
		`$lnkPath = Join-Path $desktop ($env:HH_LNK_NAME + '.lnk'); ` +
		`$ws = New-Object -ComObject WScript.Shell; ` +
		`$sc = $ws.CreateShortcut($lnkPath); ` +
		`$sc.TargetPath = $env:HH_TARGET; ` +
		`$sc.Arguments = $env:HH_ARGS; ` +
		`$sc.WorkingDirectory = $env:HH_WORKDIR; ` +
		`$sc.IconLocation = $env:HH_ICON + ',0'; ` +
		`$sc.Description = $env:HH_DESC; ` +
		`$sc.Save(); ` +
		`Write-Output $lnkPath`

	psExe := "pwsh"
	if _, err := exec.LookPath("pwsh"); err != nil {
		psExe = "powershell"
	}
	cmd := exec.Command(psExe, "-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden", "-Command", psScript)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Env = append(os.Environ(),
		"HH_LNK_NAME="+safeTitle+" (HeliosHub)",
		"HH_TARGET="+selfExe,
		"HH_ARGS=--launch-game "+gameID,
		"HH_WORKDIR="+selfDir,
		"HH_ICON="+iconPath,
		"HH_DESC=通过 HeliosHub 启动 "+gameTitle+"（自动应用 HDR / 刷新率 / 电源规则）",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("创建桌面快捷方式失败：%s", strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}

// LaunchTriggerPath returns the file path used to pass --launch-game requests
// to an already-running HeliosHub instance without opening a network port.
func LaunchTriggerPath() (string, error) {
	appData, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(appData, "HeliosHub")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return filepath.Join(dir, "launch.trigger"), nil
}

// WriteLaunchTrigger writes a game ID for the running HeliosHub instance to launch.
func WriteLaunchTrigger(gameID string) error {
	p, err := LaunchTriggerPath()
	if err != nil {
		return err
	}
	return os.WriteFile(p, []byte(strings.TrimSpace(gameID)), 0o600)
}
