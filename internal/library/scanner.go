package library

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"

	"github.com/JinSheng-oam/HeliosHub/internal/model"
	"golang.org/x/sys/windows/registry"
)

// ScanAll runs local installed-game discovery across Steam, Epic, Xbox, GOG, and custom directories.
func ScanAll(customDirs []string) ([]model.Game, map[string]int) {
	games := make([]model.Game, 0)
	byPlatform := map[string]int{
		"steam":    0,
		"epic":     0,
		"xbox":     0,
		"gog":      0,
		"hoyoplay": 0,
		"kuro":     0,
		"custom":   0,
	}

	steamGames := ScanSteam()
	games = append(games, steamGames...)
	byPlatform["steam"] = len(steamGames)

	epicGames := ScanEpic()
	games = append(games, epicGames...)
	byPlatform["epic"] = len(epicGames)

	xboxGames := ScanXbox()
	games = append(games, xboxGames...)
	byPlatform["xbox"] = len(xboxGames)

	gogGames := ScanGOG()
	games = append(games, gogGames...)
	byPlatform["gog"] = len(gogGames)

	hoyoGames := ScanHoYoPlay()
	games = append(games, hoyoGames...)
	byPlatform["hoyoplay"] = len(hoyoGames)

	kuroGames := ScanKuroGames()
	games = append(games, kuroGames...)
	byPlatform["kuro"] = len(kuroGames)

	for _, dir := range customDirs {
		cg := ScanCustomDirectory(dir)
		games = append(games, cg...)
		byPlatform["custom"] += len(cg)
	}

	// Best-effort local cover fallback for non-Steam games
	for i := range games {
		if games[i].CoverURL == "" && games[i].InstallDir != "" {
			if c := findLocalDirCover(games[i].InstallDir); c != "" {
				games[i].CoverURL = c
			}
		}
	}

	return games, byPlatform
}

// DetectPlatforms reports local store presence without mutating DB state.
func DetectPlatforms(counts map[string]int, autoSync map[string]bool) []model.PlatformStatus {
	steamRoot := findSteamPath()
	epicDir := epicManifestsDir()
	_, epicErr := os.Stat(epicDir)

	return []model.PlatformStatus{
		{
			ID:           "steam",
			Name:         "Steam 集成",
			Connected:    steamRoot != "",
			GamesFound:   counts["steam"],
			AutoSync:     autoSync["steam"],
			SupportsOAuth: false,
			StatusNote:   pathOrHint(steamRoot, "未检测到 Steam"),
		},
		{
			ID:           "epic",
			Name:         "Epic Games Store",
			Connected:    epicErr == nil,
			GamesFound:   counts["epic"],
			AutoSync:     autoSync["epic"],
			SupportsOAuth: false,
			StatusNote:   condStr(epicErr == nil, "已检测到本地游戏清单", "未检测到 Epic"),
		},
		{
			ID:           "xbox",
			Name:         "Xbox / PC Game Pass",
			Connected:    counts["xbox"] > 0 || dirExists(`C:\XboxGames`),
			GamesFound:   counts["xbox"],
			AutoSync:     autoSync["xbox"],
			SupportsOAuth: false,
			StatusNote:   condStr(counts["xbox"] > 0, "已检测到可读安装目录", "自动扫描可读 XboxGames 目录"),
		},
		{
			ID:           "gog",
			Name:         "GOG Galaxy",
			Connected:    counts["gog"] > 0 || hasGOGInstall(),
			GamesFound:   counts["gog"],
			AutoSync:     autoSync["gog"],
			SupportsOAuth: true,
			StatusNote:   condStr(counts["gog"] > 0, "已检测到本地安装游戏", "支持本地扫描；账号 OAuth 待接入"),
		},
		{
			ID:           "hoyoplay",
			Name:         "米哈游 (HoYoPlay)",
			Connected:    counts["hoyoplay"] > 0,
			GamesFound:   counts["hoyoplay"],
			AutoSync:     autoSync["hoyoplay"],
			SupportsOAuth: false,
			StatusNote:   condStr(counts["hoyoplay"] > 0, "已识别原神/星铁/绝区零/崩坏3", "支持自动扫描注册表与常见安装目录"),
		},
		{
			ID:           "kuro",
			Name:         "库洛游戏 (鸣潮)",
			Connected:    counts["kuro"] > 0,
			GamesFound:   counts["kuro"],
			AutoSync:     autoSync["kuro"],
			SupportsOAuth: false,
			StatusNote:   condStr(counts["kuro"] > 0, "已自动注入鸣潮直启参数 -krqlv=hd", "支持自动识别鸣潮并配置启动参数"),
		},
	}
}

func pathOrHint(p, fallback string) string {
	if p != "" {
		return p
	}
	return fallback
}

func condStr(ok bool, t, f string) string {
	if ok {
		return t
	}
	return f
}

func dirExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

// --- Steam ---

// listWindowsDrives returns all currently mounted drive roots (e.g. C:\, D:\, G:\).
func listWindowsDrives() []string {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	proc := kernel32.NewProc("GetLogicalDrives")
	mask, _, _ := proc.Call()
	if mask == 0 {
		return []string{`C:\`, `D:\`, `E:\`, `F:\`}
	}
	var drives []string
	for i := 0; i < 26; i++ {
		if mask&(1<<uint(i)) != 0 {
			letter := string(rune('A' + i))
			drives = append(drives, letter+`:\`)
		}
	}
	return drives
}

func findSteamPath() string {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Valve\Steam`, registry.QUERY_VALUE)
	if err == nil {
		defer k.Close()
		if val, _, err := k.GetStringValue("SteamPath"); err == nil && dirExists(val) {
			return filepath.Clean(val)
		}
	}
	for _, drive := range listWindowsDrives() {
		for _, sub := range []string{`Program Files (x86)\Steam`, `Steam`, `Game\Steam`, `Games\Steam`} {
			p := filepath.Join(drive, sub)
			if dirExists(p) {
				return p
			}
		}
	}
	return ""
}

// ScanSteam parses Steam libraryfolders.vdf and appmanifest_*.acf files.
func ScanSteam() []model.Game {
	root := findSteamPath()
	if root == "" {
		return nil
	}
	libDirs := ParseSteamLibraryFolders(root)
	seen := make(map[string]struct{})
	out := make([]model.Game, 0)

	for _, lib := range libDirs {
		steamapps := filepath.Join(lib, "steamapps")
		entries, err := os.ReadDir(steamapps)
		if err != nil {
			continue
		}
		for _, e := range entries {
			name := e.Name()
			if !strings.HasPrefix(name, "appmanifest_") || !strings.HasSuffix(name, ".acf") {
				continue
			}
			data, err := os.ReadFile(filepath.Join(steamapps, name))
			if err != nil {
				continue
			}
			g, ok := ParseSteamManifest(string(data), steamapps)
			if !ok {
				continue
			}
			if _, dup := seen[g.ID]; dup {
				continue
			}
			seen[g.ID] = struct{}{}
			// Ignore Steamworks Common Redistributables
			if g.PlatformAppID == "228980" || strings.Contains(strings.ToLower(g.Title), "steamworks common") {
				continue
			}
			cover, hero := findSteamArtwork(root, g.PlatformAppID)
			g.CoverURL = cover
			g.HeroURL = hero
			out = append(out, g)
		}
	}
	return out
}

var vdfPathRe = regexp.MustCompile(`"path"\s+"([^"]+)"`)

// ParseSteamLibraryFolders returns all Steam library root paths including the main Steam root.
func ParseSteamLibraryFolders(steamRoot string) []string {
	dirs := []string{filepath.Clean(steamRoot)}
	vdfPath := filepath.Join(steamRoot, "steamapps", "libraryfolders.vdf")
	b, err := os.ReadFile(vdfPath)
	if err != nil {
		return dirs
	}
	for _, m := range vdfPathRe.FindAllStringSubmatch(string(b), -1) {
		p := filepath.Clean(strings.ReplaceAll(m[1], `\\`, `\`))
		if dirExists(p) && !containsFold(dirs, p) {
			dirs = append(dirs, p)
		}
	}
	return dirs
}

var kvLineRe = regexp.MustCompile(`"([^"]+)"\s+"([^"]*)"`)

// ParseSteamManifest parses a Steam appmanifest_*.acf file into a Game.
func ParseSteamManifest(content, steamappsDir string) (model.Game, bool) {
	kv := make(map[string]string)
	for _, m := range kvLineRe.FindAllStringSubmatch(content, -1) {
		k := strings.ToLower(m[1])
		if _, exists := kv[k]; !exists {
			kv[k] = m[2]
		}
	}
	appID := kv["appid"]
	title := kv["name"]
	installFolder := kv["installdir"]
	if appID == "" || title == "" {
		return model.Game{}, false
	}
	fullDir := ""
	if installFolder != "" {
		fullDir = filepath.Join(steamappsDir, "common", installFolder)
	}
	exe := findPrimaryExe(fullDir)
	proc := ""
	if exe != "" {
		proc = filepath.Base(exe)
	}
	return model.Game{
		ID:            "steam-" + appID,
		Title:         title,
		Executable:    exe,
		InstallDir:    fullDir,
		LaunchURI:     "steam://rungameid/" + appID,
		Platform:      "Steam",
		PlatformAppID: appID,
		IsInstalled:   fullDir == "" || dirExists(fullDir),
		HDRSupport:    "Auto HDR",
		ProcessName:   proc,
	}, true
}

// --- Epic Games Store ---

func epicManifestsDir() string {
	pd := os.Getenv("ProgramData")
	if pd == "" {
		pd = `C:\ProgramData`
	}
	return filepath.Join(pd, "Epic", "EpicGamesLauncher", "Data", "Manifests")
}

type epicManifest struct {
	DisplayName     string `json:"DisplayName"`
	InstallLocation string `json:"InstallLocation"`
	LaunchExecutable string `json:"LaunchExecutable"`
	AppName         string `json:"AppName"`
	CatalogItemId   string `json:"CatalogItemId"`
}

// ScanEpic reads installed Epic Games Store manifests.
func ScanEpic() []model.Game {
	dir := epicManifestsDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	out := make([]model.Game, 0)
	for _, e := range entries {
		if !strings.HasSuffix(strings.ToLower(e.Name()), ".item") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		if g, ok := ParseEpicManifest(b); ok {
			out = append(out, g)
		}
	}
	return out
}

// ParseEpicManifest parses a single Epic .item manifest.
func ParseEpicManifest(data []byte) (model.Game, bool) {
	var m epicManifest
	if err := json.Unmarshal(data, &m); err != nil {
		return model.Game{}, false
	}
	if strings.TrimSpace(m.DisplayName) == "" || strings.TrimSpace(m.AppName) == "" {
		return model.Game{}, false
	}
	exe := ""
	if m.InstallLocation != "" && m.LaunchExecutable != "" {
		exe = filepath.Join(m.InstallLocation, m.LaunchExecutable)
	}
	proc := ""
	if exe != "" {
		proc = filepath.Base(exe)
	}
	return model.Game{
		ID:            "epic-" + strings.ToLower(m.AppName),
		Title:         strings.TrimSpace(m.DisplayName),
		Executable:    exe,
		InstallDir:    m.InstallLocation,
		LaunchURI:     fmt.Sprintf("com.epicgames.launcher://apps/%s?action=launch&silent=true", m.AppName),
		Platform:      "Epic",
		PlatformAppID: m.AppName,
		IsInstalled:   m.InstallLocation == "" || dirExists(m.InstallLocation),
		HDRSupport:    "Auto HDR",
		ProcessName:   proc,
	}, true
}

// --- Xbox / PC Game Pass ---

// ScanXbox inspects readable XboxGames folders across all mounted drives.
func ScanXbox() []model.Game {
	ignoredFolders := map[string]bool{
		"gamesave":              true,
		"shaders":               true,
		"cache":                 true,
		"temp":                  true,
		"system":                true,
		"modifiablewindowsapps": true,
		"wpsystem":              true,
		"windowsapps":           true,
	}
	out := make([]model.Game, 0)
	seen := make(map[string]struct{})
	for _, drive := range listWindowsDrives() {
		root := filepath.Join(drive, "XboxGames")
		entries, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			title := strings.TrimSpace(e.Name())
			if ignoredFolders[strings.ToLower(title)] {
				continue
			}
			dir := filepath.Join(root, e.Name())
			exe := findPrimaryExe(filepath.Join(dir, "Content"))
			if exe == "" {
				exe = findPrimaryExe(dir)
			}
			if exe == "" {
				continue
			}
			id := "xbox-" + shortHash(dir)
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
			out = append(out, model.Game{
				ID:          id,
				Title:       title,
				Executable:  exe,
				InstallDir:  dir,
				Platform:    "Xbox",
				IsInstalled: true,
				HDRSupport:  "Auto HDR",
				ProcessName: filepath.Base(exe),
			})
		}
	}
	return out
}

// --- GOG Galaxy ---

func hasGOGInstall() bool {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\GOG.com\Games`, registry.ENUMERATE_SUB_KEYS)
	if err == nil {
		_ = k.Close()
		return true
	}
	return dirExists(`C:\Program Files (x86)\GOG Galaxy`)
}

// ScanGOG reads installed GOG games from Windows registry without requiring OAuth.
func ScanGOG() []model.Game {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\GOG.com\Games`, registry.ENUMERATE_SUB_KEYS|registry.QUERY_VALUE)
	if err != nil {
		return nil
	}
	defer k.Close()
	subkeys, err := k.ReadSubKeyNames(-1)
	if err != nil {
		return nil
	}
	out := make([]model.Game, 0)
	for _, sk := range subkeys {
		gk, err := registry.OpenKey(k, sk, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		name, _, _ := gk.GetStringValue("gameName")
		dir, _, _ := gk.GetStringValue("path")
		exe, _, _ := gk.GetStringValue("exe")
		_ = gk.Close()
		if strings.TrimSpace(name) == "" {
			continue
		}
		if exe == "" && dir != "" {
			exe = findPrimaryExe(dir)
		}
		proc := ""
		if exe != "" {
			proc = filepath.Base(exe)
		}
		out = append(out, model.Game{
			ID:            "gog-" + sk,
			Title:         strings.TrimSpace(name),
			Executable:    exe,
			InstallDir:    dir,
			Platform:      "GOG",
			PlatformAppID: sk,
			IsInstalled:   dir == "" || dirExists(dir),
			HDRSupport:    "SDR",
			ProcessName:   proc,
		})
	}
	return out
}

// --- Custom Directories ---

// ScanCustomDirectory discovers likely game executables one or two levels deep in a user-selected directory.
func ScanCustomDirectory(root string) []model.Game {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil
	}
	out := make([]model.Game, 0)
	for _, e := range entries {
		full := filepath.Join(root, e.Name())
		if e.IsDir() {
			exe := findPrimaryExe(full)
			if exe == "" {
				continue
			}
			out = append(out, model.Game{
				ID:          "custom-" + shortHash(exe),
				Title:       strings.TrimSpace(e.Name()),
				Executable:  exe,
				InstallDir:  full,
				Platform:    "Custom",
				IsInstalled: true,
				HDRSupport:  "Auto HDR",
				ProcessName: filepath.Base(exe),
			})
		} else if strings.HasSuffix(strings.ToLower(e.Name()), ".exe") && !isIgnoredExe(e.Name()) {
			title := strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
			out = append(out, model.Game{
				ID:          "custom-" + shortHash(full),
				Title:       title,
				Executable:  full,
				InstallDir:  root,
				Platform:    "Custom",
				IsInstalled: true,
				HDRSupport:  "Auto HDR",
				ProcessName: e.Name(),
			})
		}
	}
	return out
}

var ignoredExeKeywords = []string{
	"unins", "setup", "install", "redist", "vcredist", "dxsetup",
	"crashreport", "crashhandler", "unitycrash", "updater", "patcher",
	"benchmark", "config", "launcherhelper", "easyanticheat", "battleye",
}

func isIgnoredExe(name string) bool {
	lower := strings.ToLower(name)
	for _, kw := range ignoredExeKeywords {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

// findPrimaryExe picks the largest plausible game executable in a directory (depth <= 2).
func findPrimaryExe(dir string) string {
	if !dirExists(dir) {
		return ""
	}
	type candidate struct {
		path string
		size int64
	}
	var cands []candidate
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(dir, path)
		depth := strings.Count(rel, string(filepath.Separator))
		if d.IsDir() {
			if depth >= 2 {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(strings.ToLower(d.Name()), ".exe") && !isIgnoredExe(d.Name()) {
			if info, err := d.Info(); err == nil {
				cands = append(cands, candidate{path: path, size: info.Size()})
			}
		}
		return nil
	})
	if len(cands) == 0 {
		return ""
	}
	sort.Slice(cands, func(i, j int) bool {
		return cands[i].size > cands[j].size
	})
	return cands[0].path
}

func findSteamArtwork(steamRoot, appID string) (coverURL, heroURL string) {
	cacheDir := filepath.Join(steamRoot, "appcache", "librarycache", appID)
	findFile := func(candidates []string) string {
		// Check direct files first
		for _, name := range candidates {
			p := filepath.Join(cacheDir, name)
			if fileExists(p) {
				return localCoverURL(p)
			}
		}
		// Newer Steam versions may place artwork inside a nested hash subfolder
		entries, err := os.ReadDir(cacheDir)
		if err != nil {
			return ""
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			for _, name := range candidates {
				p := filepath.Join(cacheDir, e.Name(), name)
				if fileExists(p) {
					return localCoverURL(p)
				}
			}
		}
		return ""
	}

	coverURL = findFile([]string{
		"library_600x900_schinese.jpg",
		"library_600x900.jpg",
		"header_schinese.jpg",
		"header.jpg",
	})
	heroURL = findFile([]string{
		"library_hero.jpg",
		"header_schinese.jpg",
		"header.jpg",
	})

	// Fallback to official Steam CDN if not present in local cache
	if coverURL == "" {
		coverURL = fmt.Sprintf("https://cdn.akamai.steamstatic.com/steam/apps/%s/library_600x900.jpg", appID)
	}
	if heroURL == "" {
		heroURL = fmt.Sprintf("https://cdn.akamai.steamstatic.com/steam/apps/%s/library_hero.jpg", appID)
	}
	return coverURL, heroURL
}

func findLocalDirCover(dir string) string {
	for _, name := range []string{"cover.jpg", "cover.png", "poster.jpg", "poster.png", "folder.jpg", "folder.png"} {
		p := filepath.Join(dir, name)
		if fileExists(p) {
			return localCoverURL(p)
		}
	}
	return ""
}

func localCoverURL(absPath string) string {
	return "/local-cover?path=" + url.QueryEscape(filepath.Clean(absPath))
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

func shortHash(s string) string {
	sum := sha1.Sum([]byte(strings.ToLower(filepath.Clean(s))))
	return hex.EncodeToString(sum[:6])
}

func containsFold(list []string, target string) bool {
	for _, item := range list {
		if strings.EqualFold(item, target) {
			return true
		}
	}
	return false
}
