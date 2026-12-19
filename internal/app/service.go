package app

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/JinSheng-oam/HeliosHub/internal/desktop"
	"github.com/JinSheng-oam/HeliosHub/internal/display"
	"github.com/JinSheng-oam/HeliosHub/internal/library"
	"github.com/JinSheng-oam/HeliosHub/internal/model"
	"github.com/JinSheng-oam/HeliosHub/internal/power"
	"github.com/JinSheng-oam/HeliosHub/internal/store"
	"github.com/JinSheng-oam/HeliosHub/internal/watcher"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// HeliosService is the main Wails v3 service exposed to the frontend UI.
type HeliosService struct {
	app               *application.App
	window            *application.WebviewWindow
	hdrMenuItem       *application.MenuItem
	store             *store.Store
	display           display.Manager
	power             power.Manager
	watcher           *watcher.Watcher
	hotkey            *desktop.HotkeyManager
	pendingLaunchGame string
	triggerStopCh     chan struct{}
}

// NewHeliosService creates a HeliosService with real Windows integrations.
func NewHeliosService(s *store.Store) *HeliosService {
	svc := &HeliosService{
		store:         s,
		display:       display.NewManager(),
		power:         power.NewManager(),
		triggerStopCh: make(chan struct{}),
	}
	svc.watcher = watcher.New(s, svc.display, svc.power, func(gameID string, running bool, message string) {
		svc.emit("game:state_changed", map[string]any{
			"gameId":  gameID,
			"running": running,
			"message": message,
		})
		svc.emitStatus()
	})
	svc.hotkey = desktop.NewHotkeyManager(func() {
		_, _ = svc.TogglePrimaryHDR()
	})
	return svc
}

// SetApp attaches the Wails application instance for event emission and dialogs.
func (s *HeliosService) SetApp(app *application.App) {
	s.app = app
}

// SetWindow attaches the main webview window so runtime DWM backdrop changes take effect immediately.
func (s *HeliosService) SetWindow(w *application.WebviewWindow) {
	s.window = w
}

// SetPendingLaunchGame queues a game ID passed via --launch-game to launch right after startup.
func (s *HeliosService) SetPendingLaunchGame(gameID string) {
	s.pendingLaunchGame = strings.TrimSpace(gameID)
}

// SetTrayHDRItem attaches the tray HDR menu item so its label reflects live HDR state.
func (s *HeliosService) SetTrayHDRItem(item *application.MenuItem) {
	s.hdrMenuItem = item
	s.refreshTrayHDRLabel()
}

func (s *HeliosService) refreshTrayHDRLabel() {
	if s.hdrMenuItem == nil {
		return
	}
	settings, _ := s.store.GetSettings()
	if disp, err := s.display.GetDisplay(settings.TargetDisplayID); err == nil {
		if disp.HDREnabled {
			s.hdrMenuItem.SetLabel("切换 HDR（当前：开）")
		} else {
			s.hdrMenuItem.SetLabel("切换 HDR（当前：关）")
		}
	}
}

func (s *HeliosService) applyWindowBackdrop(enabled bool, style string) {
	if s.window == nil {
		return
	}
	hwnd := uintptr(s.window.NativeWindow())
	if hwnd != 0 {
		_ = desktop.ApplyWindowBackdrop(hwnd, enabled, style)
	}
}

// ServiceStartup runs when Wails starts the service.
func (s *HeliosService) ServiceStartup(ctx context.Context, options application.ServiceOptions) error {
	_ = s.watcher.RecoverPendingBaseline()
	s.watcher.StartHook()

	if settings, err := s.store.GetSettings(); err == nil {
		if settings.GlobalHotkeyHDR != "" {
			if hkErr := s.hotkey.Start(settings.GlobalHotkeyHDR); hkErr != nil {
				s.emit("hotkey:warning", fmt.Sprintf("全局热键 %s 已被占用，请在「设置 → 通用」中更换组合键", settings.GlobalHotkeyHDR))
			}
		}
		s.applyWindowBackdrop(settings.DesktopBackdrop, settings.BackdropStyle)
	}
	// If built-in presets still hold legacy placeholder 4K/144Hz values on first run, align them once.
	go func() {
		if presets, err := s.store.ListPresets(); err == nil {
			for _, p := range presets {
				if p.ID == "preset-cinematic-hdr" && p.Resolution == "3840x2160" && p.RefreshRate == 144 {
					_, _ = s.SyncPresetsToDisplay()
					break
				}
			}
		}
	}()
	// Listen for --launch-game triggers sent from desktop shortcuts while already running.
	go s.watchLaunchTriggers()

	// If launched directly from a desktop shortcut, start the target game after initialization.
	if s.pendingLaunchGame != "" {
		gid := s.pendingLaunchGame
		s.pendingLaunchGame = ""
		go func() {
			time.Sleep(400 * time.Millisecond)
			_ = s.LaunchGame(gid)
		}()
	}

	// Silent startup update check when enabled
	go func() {
		time.Sleep(3 * time.Second)
		if cfg, err := s.store.GetSettings(); err == nil && cfg.AutoCheckUpdates {
			info := desktop.CheckForUpdatesWithProxy(cfg.ProxyMode, cfg.CustomProxyURL)
			if info.UpdateAvailable {
				s.emit("update:available", info)
			}
		}
	}()
	return nil
}

// ServiceShutdown runs on graceful exit.
func (s *HeliosService) ServiceShutdown() error {
	select {
	case <-s.triggerStopCh:
	default:
		close(s.triggerStopCh)
	}
	s.hotkey.Stop()
	s.watcher.Stop()
	return s.store.Close()
}

func (s *HeliosService) watchLaunchTriggers() {
	triggerPath, err := desktop.LaunchTriggerPath()
	if err != nil {
		return
	}
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-s.triggerStopCh:
			return
		case <-ticker.C:
			raw, err := os.ReadFile(triggerPath)
			if err != nil {
				continue
			}
			_ = os.Remove(triggerPath)
			gid := strings.TrimSpace(string(raw))
			if gid != "" {
				go func() {
					_ = s.LaunchGame(gid)
				}()
			}
		}
	}
}

func (s *HeliosService) emit(name string, data any) {
	if s.app != nil && s.app.Event != nil {
		s.app.Event.Emit(name, data)
	}
}

func (s *HeliosService) emitStatus() {
	s.refreshTrayHDRLabel()
	if st, err := s.GetAppStatus(); err == nil {
		s.emit("status:changed", st)
	}
}

// --- Status & Displays ---

func (s *HeliosService) GetAppStatus() (model.AppStatus, error) {
	games, err := s.store.ListGames()
	if err != nil {
		return model.AppStatus{}, err
	}
	ready := 0
	activeTitle := ""
	activeID := s.watcher.ActiveGameID()
	for _, g := range games {
		if g.IsInstalled {
			ready++
		}
		if g.ID == activeID {
			activeTitle = g.Title
		}
	}
	settings, _ := s.store.GetSettings()
	hdrState := "未检测到 Win11 HDR"
	if disp, err := s.display.GetDisplay(settings.TargetDisplayID); err == nil {
		if disp.HDREnabled {
			hdrState = "Win11 HDR 已开启"
		} else if disp.HDRSupported {
			hdrState = "已检测到 Win11 HDR"
		} else {
			hdrState = "当前为 SDR 显示器"
		}
	}
	return model.AppStatus{
		CurrentVersion:  desktop.CurrentVersion,
		Connected:       true,
		GamesReady:      ready,
		WindowsHDRState: hdrState,
		ActiveGameTitle: activeTitle,
	}, nil
}

func (s *HeliosService) ListDisplays() ([]model.DisplayInfo, error) {
	return s.display.ListDisplays()
}

func (s *HeliosService) TogglePrimaryHDR() (model.DisplayInfo, error) {
	settings, _ := s.store.GetSettings()
	disp, err := s.display.GetDisplay(settings.TargetDisplayID)
	if err != nil {
		return model.DisplayInfo{}, err
	}
	next := !disp.HDREnabled
	if err := s.display.SetHDR(disp.DeviceName, next); err != nil {
		return disp, err
	}
	updated, err := s.display.GetDisplay(disp.DeviceName)
	if err == nil {
		s.emit("hdr:changed", updated)
	}
	s.emitStatus()
	return updated, err
}

func (s *HeliosService) SetDisplayHDR(displayID string, enable bool) (model.DisplayInfo, error) {
	if err := s.display.SetHDR(displayID, enable); err != nil {
		return model.DisplayInfo{}, err
	}
	updated, err := s.display.GetDisplay(displayID)
	if err == nil {
		s.emit("hdr:changed", updated)
	}
	s.emitStatus()
	return updated, err
}

func (s *HeliosService) SetTargetDisplay(displayID string) (model.AppSettings, error) {
	settings, err := s.store.GetSettings()
	if err != nil {
		return model.AppSettings{}, err
	}
	settings.TargetDisplayID = displayID
	if err := s.store.SaveSettings(settings); err != nil {
		return model.AppSettings{}, err
	}
	s.emitStatus()
	return settings, nil
}

func (s *HeliosService) OpenHDRCalibration() error {
	return s.display.OpenHDRCalibration()
}

func (s *HeliosService) IdentifyDisplays() error {
	return s.display.IdentifyDisplays()
}

func (s *HeliosService) ListPowerPlans() ([]model.PowerPlan, error) {
	return s.power.ListPlans()
}

// --- Library & Games ---

func (s *HeliosService) ListGames() ([]model.Game, error) {
	games, err := s.store.ListGames()
	if err != nil {
		return nil, err
	}
	activeID := s.watcher.ActiveGameID()
	for i := range games {
		games[i].IsRunning = games[i].ID == activeID
	}
	return games, nil
}

func (s *HeliosService) ScanLibrary() (model.ScanResult, error) {
	settings, _ := s.store.GetSettings()
	s.emit("library:scan_progress", map[string]any{"scanning": true, "message": "正在扫描 Steam / Epic / Xbox / GOG..."})

	found, byPlatform := library.ScanAll(settings.CustomGameDirectories)
	added := 0
	updated := 0
	for _, g := range found {
		isNew, err := s.store.MergeScannedGame(g)
		if err != nil {
			continue
		}
		if isNew {
			added++
		} else {
			updated++
		}
	}

	res := model.ScanResult{
		TotalFound: len(found),
		Added:      added,
		Updated:    updated,
		ByPlatform: byPlatform,
		Message:    fmt.Sprintf("共发现 %d 款游戏（新增 %d，更新 %d）", len(found), added, updated),
	}
	s.emit("library:scan_progress", map[string]any{"scanning": false, "message": res.Message})
	s.emitStatus()
	return res, nil
}

func (s *HeliosService) BrowseExecutable() (string, error) {
	if s.app == nil {
		return "", fmt.Errorf("app not initialized")
	}
	return s.app.Dialog.OpenFile().
		SetTitle("选择游戏可执行文件").
		AddFilter("可执行文件 (*.exe)", "*.exe").
		PromptForSingleSelection()
}

func (s *HeliosService) BrowseDirectory() (string, error) {
	if s.app == nil {
		return "", fmt.Errorf("app not initialized")
	}
	return s.app.Dialog.OpenFile().
		SetTitle("选择自定义游戏目录").
		CanChooseDirectories(true).
		CanChooseFiles(false).
		PromptForSingleSelection()
}

func (s *HeliosService) BrowseImage() (string, error) {
	if s.app == nil {
		return "", fmt.Errorf("app not initialized")
	}
	p, err := s.app.Dialog.OpenFile().
		SetTitle("选择封面/背景图片").
		AddFilter("图片文件 (*.jpg;*.jpeg;*.png;*.webp)", "*.jpg;*.jpeg;*.png;*.webp").
		PromptForSingleSelection()
	if err != nil || strings.TrimSpace(p) == "" {
		return "", err
	}
	return "/local-cover?path=" + url.QueryEscape(filepath.Clean(p)), nil
}

func (s *HeliosService) AddGame(req model.AddGameRequest) (model.Game, error) {
	exe := strings.TrimSpace(req.Executable)
	if exe == "" {
		return model.Game{}, fmt.Errorf("executable path is required")
	}
	title := strings.TrimSpace(req.Title)
	launchArgs := strings.TrimSpace(req.LaunchArgs)
	processName := filepath.Base(exe)
	hdr := strings.TrimSpace(req.HDRSupport)
	if sigTitle, sigArgs, sigProc, sigHDR, ok := library.MatchACGSigByExecutable(exe); ok {
		if title == "" {
			title = sigTitle
		}
		if launchArgs == "" && sigArgs != "" {
			launchArgs = sigArgs
		}
		if sigProc != "" {
			processName = sigProc
		}
		if hdr == "" {
			hdr = sigHDR
		}
	}
	if title == "" {
		title = strings.TrimSuffix(filepath.Base(exe), filepath.Ext(exe))
	}
	platform := strings.TrimSpace(req.Platform)
	if platform == "" {
		platform = "Custom"
	}
	if hdr == "" {
		hdr = "Auto HDR"
	}
	sum := sha1.Sum([]byte(strings.ToLower(filepath.Clean(exe))))
	g := model.Game{
		ID:          "custom-" + hex.EncodeToString(sum[:6]),
		Title:       title,
		Executable:  exe,
		InstallDir:  filepath.Dir(exe),
		LaunchArgs:  launchArgs,
		Platform:    platform,
		CoverURL:    strings.TrimSpace(req.CoverURL),
		IsInstalled: fileExists(exe),
		HDRSupport:  hdr,
		ProcessName: processName,
		PresetID:    req.PresetID,
		CreatedAt:   time.Now().UTC(),
	}
	if err := s.store.UpsertGame(g); err != nil {
		return model.Game{}, err
	}
	if g.PresetID != "" {
		_ = s.store.LinkGameToPreset(g.ID, g.PresetID, true)
	}
	s.emitStatus()
	return g, nil
}

func (s *HeliosService) UpdateGame(req model.UpdateGameRequest) (model.Game, error) {
	g, err := s.store.GetGame(req.ID)
	if err != nil {
		return model.Game{}, err
	}
	if req.Title != "" {
		g.Title = strings.TrimSpace(req.Title)
	}
	if req.LaunchArgs != "" {
		g.LaunchArgs = strings.TrimSpace(req.LaunchArgs)
	}
	if req.HDRSupport != "" {
		g.HDRSupport = req.HDRSupport
		// Sync real Windows 11 per-app Auto HDR flag in HKCU\...\UserGpuPreferences.
		_ = display.SetAppAutoHDR(g.Executable, req.HDRSupport == "Auto HDR")
	}
	if req.CoverURL != "" {
		g.CoverURL = strings.TrimSpace(req.CoverURL)
		g.HeroURL = strings.TrimSpace(req.CoverURL)
	}
	if req.ProcessName != "" {
		g.ProcessName = strings.TrimSpace(req.ProcessName)
	}
	if req.IsFavorite != nil {
		g.IsFavorite = *req.IsFavorite
	}
	if req.ClearAutoHDR {
		g.AutoHDREnabled = nil
	} else if req.AutoHDREnabled != nil {
		g.AutoHDREnabled = req.AutoHDREnabled
	}
	if req.TargetRefresh != nil {
		g.TargetRefresh = *req.TargetRefresh
	}
	if req.TargetPower != nil {
		g.TargetPower = *req.TargetPower
	}
	if req.PresetID != nil {
		g.PresetID = *req.PresetID
		if g.PresetID != "" {
			_ = s.store.LinkGameToPreset(g.ID, g.PresetID, true)
		}
	}
	if err := s.store.UpsertGame(g); err != nil {
		return model.Game{}, err
	}
	return g, nil
}

func (s *HeliosService) DeleteGame(id string) error {
	err := s.store.DeleteGame(id)
	s.emitStatus()
	return err
}

func (s *HeliosService) LaunchGame(id string) error {
	return s.watcher.LaunchGame(id)
}

func (s *HeliosService) CreateGameShortcut(id string) (string, error) {
	g, err := s.store.GetGame(id)
	if err != nil {
		return "", err
	}
	return desktop.CreateGameShortcut(g.ID, g.Title, g.Executable)
}

func (s *HeliosService) RestoreSystemState() error {
	err := s.watcher.RestoreActiveBaseline()
	s.emitStatus()
	return err
}

func (s *HeliosService) ListPlatforms() ([]model.PlatformStatus, error) {
	games, err := s.store.ListGames()
	if err != nil {
		return nil, err
	}
	counts := map[string]int{"steam": 0, "epic": 0, "xbox": 0, "gog": 0, "hoyoplay": 0, "kuro": 0, "custom": 0}
	for _, g := range games {
		counts[strings.ToLower(g.Platform)]++
	}
	settings, _ := s.store.GetSettings()
	return library.DetectPlatforms(counts, settings.PlatformAutoSync), nil
}

// --- Presets & Automations ---

func (s *HeliosService) ListPresets() ([]model.Preset, error) {
	return s.store.ListPresets()
}

func (s *HeliosService) SavePreset(p model.Preset) (model.Preset, error) {
	if strings.TrimSpace(p.Name) == "" {
		return model.Preset{}, fmt.Errorf("preset name is required")
	}
	if p.ID == "" {
		p.ID = fmt.Sprintf("preset-%d", time.Now().UnixNano())
	}
	if p.Icon == "" {
		p.Icon = "sliders"
	}
	if err := s.store.UpsertPreset(p); err != nil {
		return model.Preset{}, err
	}
	return p, nil
}

func (s *HeliosService) DeletePreset(id string) error {
	return s.store.DeletePreset(id)
}

// SyncPresetsToDisplay updates built-in presets to match the target display's native resolution and refresh rates.
func (s *HeliosService) SyncPresetsToDisplay() ([]model.Preset, error) {
	settings, _ := s.store.GetSettings()
	disp, err := s.display.GetDisplay(settings.TargetDisplayID)
	if err != nil {
		return nil, err
	}
	presets, err := s.store.ListPresets()
	if err != nil {
		return nil, err
	}

	nativeRes := ""
	if disp.Width > 0 && disp.Height > 0 {
		nativeRes = fmt.Sprintf("%dx%d", disp.Width, disp.Height)
	}
	maxHz := disp.RefreshRate
	for _, r := range disp.AvailableRates {
		if r > maxHz {
			maxHz = r
		}
	}
	pickClosestOrMax := func(target int) int {
		if len(disp.AvailableRates) == 0 {
			if maxHz > 0 && target > maxHz {
				return maxHz
			}
			return target
		}
		best := 0
		for _, r := range disp.AvailableRates {
			if r <= target && r > best {
				best = r
			}
		}
		if best > 0 {
			return best
		}
		return disp.AvailableRates[0]
	}

	for _, p := range presets {
		if !p.IsBuiltin {
			continue
		}
		p.Resolution = nativeRes
		switch p.ID {
		case "preset-cinematic-hdr":
			p.RefreshRate = disp.RefreshRate
			if disp.PeakNits > 0 {
				p.PeakNits = disp.PeakNits
			}
		case "preset-esports":
			p.RefreshRate = maxHz
		case "preset-night-warm":
			p.RefreshRate = pickClosestOrMax(120)
		case "preset-sdr-classic":
			p.RefreshRate = pickClosestOrMax(60)
		}
		_ = s.store.UpsertPreset(p)
	}
	return s.store.ListPresets()
}

func (s *HeliosService) ListGameAutomations() ([]model.GameAutomation, error) {
	return s.store.ListGameAutomations()
}

func (s *HeliosService) LinkGameToPreset(gameID, presetID string, enabled bool) error {
	return s.store.LinkGameToPreset(gameID, presetID, enabled)
}

func (s *HeliosService) ToggleGameAutomation(id string, enabled bool) error {
	return s.store.ToggleGameAutomation(id, enabled)
}

func (s *HeliosService) DeleteGameAutomation(id string) error {
	return s.store.DeleteGameAutomation(id)
}

// --- Settings & OS ---

func (s *HeliosService) GetSettings() (model.AppSettings, error) {
	settings, err := s.store.GetSettings()
	if err != nil {
		return model.AppSettings{}, err
	}
	settings.StartWithWindows = desktop.IsStartWithWindows()
	return settings, nil
}

func (s *HeliosService) SaveSettings(settings model.AppSettings) (model.AppSettings, error) {
	prev, _ := s.store.GetSettings()

	// Sync Start with Windows registry entry.
	_ = desktop.SetStartWithWindows(settings.StartWithWindows)

	// Re-register global hotkey if changed.
	if settings.GlobalHotkeyHDR != prev.GlobalHotkeyHDR {
		if strings.TrimSpace(settings.GlobalHotkeyHDR) == "" {
			s.hotkey.Stop()
		} else if hkErr := s.hotkey.Start(settings.GlobalHotkeyHDR); hkErr != nil {
			s.emit("hotkey:warning", fmt.Sprintf("全局热键 %s 已被占用，请更换其他组合键", settings.GlobalHotkeyHDR))
		}
	}

	// Best-effort SDR White Level attempt from DisplayTuning peak brightness if changed.
	if settings.DisplayTuning.PeakBrightnessNits != prev.DisplayTuning.PeakBrightnessNits {
		// Map only safe SDR white range only if user adjusts; keep honest hardware note.
		settings.DisplayTuning.SDRWhiteLevelApplied = false
		settings.DisplayTuning.HardwareNote = "配置已保存在本地。Windows 公共 API 暂不开放任意显示器的 HDR 色调曲线、黑位或饱和度滑块，请使用 Windows HDR 校准工具生成 ICC 配置文件。"
	}

	if settings.DesktopBackdrop != prev.DesktopBackdrop || settings.BackdropStyle != prev.BackdropStyle {
		s.applyWindowBackdrop(settings.DesktopBackdrop, settings.BackdropStyle)
	}

	if err := s.store.SaveSettings(settings); err != nil {
		return model.AppSettings{}, err
	}
	return settings, nil
}

func (s *HeliosService) AddCustomGameDirectory(dir string) (model.AppSettings, error) {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return s.store.GetSettings()
	}
	settings, err := s.store.GetSettings()
	if err != nil {
		return model.AppSettings{}, err
	}
	for _, existing := range settings.CustomGameDirectories {
		if strings.EqualFold(existing, dir) {
			return settings, nil
		}
	}
	settings.CustomGameDirectories = append(settings.CustomGameDirectories, dir)
	if err := s.store.SaveSettings(settings); err != nil {
		return model.AppSettings{}, err
	}
	return settings, nil
}

func (s *HeliosService) RemoveCustomGameDirectory(dir string) (model.AppSettings, error) {
	settings, err := s.store.GetSettings()
	if err != nil {
		return model.AppSettings{}, err
	}
	next := make([]string, 0, len(settings.CustomGameDirectories))
	for _, d := range settings.CustomGameDirectories {
		if !strings.EqualFold(d, dir) {
			next = append(next, d)
		}
	}
	settings.CustomGameDirectories = next
	if err := s.store.SaveSettings(settings); err != nil {
		return model.AppSettings{}, err
	}
	return settings, nil
}

func (s *HeliosService) CheckForUpdates() model.UpdateInfo {
	settings, _ := s.store.GetSettings()
	return desktop.CheckForUpdatesWithProxy(settings.ProxyMode, settings.CustomProxyURL)
}

func (s *HeliosService) GetSystemProxy() string {
	return desktop.ReadWindowsSystemProxy()
}

func (s *HeliosService) DownloadUpdate(info model.UpdateInfo) (string, error) {
	settings, _ := s.store.GetSettings()
	return desktop.DownloadUpdate(info, settings.ProxyMode, settings.CustomProxyURL, func(p model.UpdateProgress) {
		s.emit("update:progress", p)
	})
}

func (s *HeliosService) InstallUpdateAndRestart(filePath string) error {
	if err := desktop.LaunchUpdaterAndExit(filePath); err != nil {
		return err
	}
	go func() {
		time.Sleep(150 * time.Millisecond)
		s.hotkey.Stop()
		s.watcher.Stop()
		_ = s.store.Close()
		os.Exit(0)
	}()
	return nil
}

// ConfirmClose handles the user's choice from the first-time close confirmation dialog.
// action must be "tray" or "exit".
func (s *HeliosService) ConfirmClose(action string, remember bool) error {
	if action != "tray" && action != "exit" {
		return fmt.Errorf("invalid close action: %s", action)
	}
	if remember {
		if settings, err := s.store.GetSettings(); err == nil {
			settings.CloseAction = action
			settings.MinimizeToTrayOnClose = (action == "tray")
			_ = s.store.SaveSettings(settings)
		}
	}
	if action == "tray" {
		if s.window != nil {
			s.window.Hide()
		}
		return nil
	}
	go func() {
		time.Sleep(80 * time.Millisecond)
		s.hotkey.Stop()
		s.watcher.Stop()
		_ = s.store.Close()
		os.Exit(0)
	}()
	return nil
}

func (s *HeliosService) OpenURL(url string) error {
	if s.app != nil && s.app.Browser != nil {
		return s.app.Browser.OpenURL(url)
	}
	return nil
}

type configBackup struct {
	Version    string        `json:"version"`
	ExportedAt string        `json:"exportedAt"`
	Settings   model.AppSettings `json:"settings"`
	Presets    []model.Preset    `json:"presets"`
	Games      []model.Game      `json:"games"`
}

// ExportConfig saves user settings, presets, and game overrides/metadata to a JSON backup file.
func (s *HeliosService) ExportConfig() (string, error) {
	if s.app == nil {
		return "", fmt.Errorf("应用尚未初始化")
	}
	dest, err := s.app.Dialog.SaveFile().
		SetMessage("导出 HeliosHub 配置备份").
		SetFilename("HeliosHub-backup.json").
		AddFilter("JSON 备份 (*.json)", "*.json").
		PromptForSingleSelection()
	if err != nil || strings.TrimSpace(dest) == "" {
		return "", err
	}

	settings, _ := s.store.GetSettings()
	presets, _ := s.store.ListPresets()
	games, _ := s.store.ListGames()
	payload := configBackup{
		Version:    desktop.CurrentVersion,
		ExportedAt: time.Now().Format(time.RFC3339),
		Settings:   settings,
		Presets:    presets,
		Games:      games,
	}
	b, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return "", fmt.Errorf("序列化配置失败：%w", err)
	}
	if err := os.WriteFile(dest, b, 0o644); err != nil {
		return "", fmt.Errorf("写入备份文件失败：%w", err)
	}
	return dest, nil
}

// ImportConfig loads a JSON backup file and restores settings, presets, and games.
func (s *HeliosService) ImportConfig() (string, error) {
	if s.app == nil {
		return "", fmt.Errorf("应用尚未初始化")
	}
	src, err := s.app.Dialog.OpenFile().
		SetTitle("导入 HeliosHub 配置备份").
		AddFilter("JSON 备份 (*.json)", "*.json").
		PromptForSingleSelection()
	if err != nil || strings.TrimSpace(src) == "" {
		return "", err
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return "", fmt.Errorf("读取备份文件失败：%w", err)
	}
	var payload configBackup
	if err := json.Unmarshal(data, &payload); err != nil {
		return "", fmt.Errorf("备份文件格式无效：%w", err)
	}
	if payload.Settings.AppTheme != "" || payload.Settings.CloseAction != "" {
		_ = s.store.SaveSettings(payload.Settings)
		s.applyWindowBackdrop(payload.Settings.DesktopBackdrop, payload.Settings.BackdropStyle)
	}
	for _, p := range payload.Presets {
		if strings.TrimSpace(p.Name) != "" {
			_ = s.store.UpsertPreset(p)
		}
	}
	for _, g := range payload.Games {
		if strings.TrimSpace(g.ID) != "" && strings.TrimSpace(g.Title) != "" {
			_ = s.store.UpsertGame(g)
		}
	}
	s.emitStatus()
	return fmt.Sprintf("已恢复 %d 个预设与 %d 款游戏配置", len(payload.Presets), len(payload.Games)), nil
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}
