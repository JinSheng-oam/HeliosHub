package watcher

import (
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/JinSheng-oam/HeliosHub/internal/display"
	"github.com/JinSheng-oam/HeliosHub/internal/model"
	"github.com/JinSheng-oam/HeliosHub/internal/power"
	"github.com/JinSheng-oam/HeliosHub/internal/store"
)

// EventHandler receives game session lifecycle updates.
type EventHandler func(gameID string, running bool, message string)

// Watcher handles launching games, applying automation rules, monitoring processes,
// detecting external launcher starts, and rolling back display/power state on exit.
type Watcher struct {
	store   *store.Store
	display display.Manager
	power   power.Manager
	onEvent EventHandler

	mu           sync.Mutex
	activeGameID string
	startedAt    time.Time
	baseline     *model.SystemBaseline
	stopCh       chan struct{}
	hookRunning  bool
}

// New creates a new process watcher.
func New(s *store.Store, d display.Manager, p power.Manager, onEvent EventHandler) *Watcher {
	return &Watcher{
		store:   s,
		display: d,
		power:   p,
		onEvent: onEvent,
		stopCh:  make(chan struct{}),
	}
}

// ActiveGameID returns the currently monitored game ID, if any.
func (w *Watcher) ActiveGameID() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.activeGameID
}

// StartHook starts background detection for externally launched library games.
func (w *Watcher) StartHook() {
	w.mu.Lock()
	if w.hookRunning {
		w.mu.Unlock()
		return
	}
	w.hookRunning = true
	w.mu.Unlock()

	go w.hookLoop()
}

// Stop stops the background monitoring loop.
func (w *Watcher) Stop() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.hookRunning {
		close(w.stopCh)
		w.hookRunning = false
	}
}

// RecoverPendingBaseline restores any baseline left behind after an unexpected exit.
func (w *Watcher) RecoverPendingBaseline() error {
	b, err := w.store.LoadBaseline()
	if err != nil || b == nil {
		return err
	}
	_ = w.restoreBaseline(b)
	return w.store.SaveBaseline(nil)
}

// RestoreActiveBaseline manually rolls back the active (or persisted) baseline immediately.
func (w *Watcher) RestoreActiveBaseline() error {
	w.mu.Lock()
	b := w.baseline
	activeID := w.activeGameID
	w.baseline = nil
	w.activeGameID = ""
	w.mu.Unlock()

	if b == nil {
		var err error
		b, err = w.store.LoadBaseline()
		if err != nil {
			return err
		}
		if b == nil {
			return fmt.Errorf("当前没有需要恢复的显示状态快照")
		}
	}
	err := w.restoreBaseline(b)
	_ = w.store.SaveBaseline(nil)
	if w.onEvent != nil && activeID != "" {
		w.onEvent(activeID, false, "已手动恢复系统显示状态")
	}
	return err
}

// LaunchGame snapshots baseline state, applies automation rules, launches the game, and starts exit monitoring.
func (w *Watcher) LaunchGame(gameID string) error {
	game, err := w.store.GetGame(gameID)
	if err != nil {
		return err
	}
	settings, err := w.store.GetSettings()
	if err != nil {
		return err
	}

	baseline, err := w.captureBaseline(settings, game)
	if err == nil && baseline != nil {
		w.mu.Lock()
		w.baseline = baseline
		w.activeGameID = game.ID
		w.startedAt = time.Now()
		w.mu.Unlock()
		_ = w.store.SaveBaseline(baseline)
		w.applyAutomation(settings, game, baseline.DisplayID)
	}

	if err := startGameProcess(game); err != nil {
		// Roll back immediately if launch failed.
		if baseline != nil {
			_ = w.restoreBaseline(baseline)
			_ = w.store.SaveBaseline(nil)
		}
		w.mu.Lock()
		w.activeGameID = ""
		w.baseline = nil
		w.mu.Unlock()
		return err
	}

	if w.onEvent != nil {
		w.onEvent(game.ID, true, fmt.Sprintf("已启动 %s", game.Title))
	}

	go w.monitorGameExit(game, settings)
	return nil
}

func startGameProcess(game model.Game) error {
	if game.Executable != "" {
		workDir := game.InstallDir
		if workDir == "" {
			workDir = filepath.Dir(game.Executable)
		}
		var args []string
		if strings.TrimSpace(game.LaunchArgs) != "" {
			args = splitLaunchArgs(game.LaunchArgs)
		}
		cmd := exec.Command(game.Executable, args...)
		cmd.Dir = workDir
		err := cmd.Start()
		if err == nil {
			return nil
		}
		// Games requiring admin rights (e.g. Wuthering Waves, Genshin Impact, anti-cheat titles)
		// fail CreateProcessW with ERROR_ELEVATION_REQUIRED (740); retry via ShellExecuteW "runas".
		if errors.Is(err, syscall.Errno(740)) || strings.Contains(strings.ToLower(err.Error()), "requires elevation") {
			if seErr := shellExecuteRunAs(game.Executable, game.LaunchArgs, workDir); seErr != nil {
				return friendlyLaunchError(game.Title, seErr)
			}
			return nil
		}
		return friendlyLaunchError(game.Title, err)
	}
	if game.LaunchURI != "" {
		cmd := exec.Command("cmd", "/c", "start", "", game.LaunchURI)
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		if err := cmd.Start(); err != nil {
			return friendlyLaunchError(game.Title, err)
		}
		return nil
	}
	return fmt.Errorf("「%s」未配置可执行文件或启动链接", game.Title)
}

func shellExecuteRunAs(exe, args, workDir string) error {
	verbPtr, err := syscall.UTF16PtrFromString("runas")
	if err != nil {
		return err
	}
	exePtr, err := syscall.UTF16PtrFromString(exe)
	if err != nil {
		return err
	}
	var argsPtr *uint16
	if strings.TrimSpace(args) != "" {
		argsPtr, _ = syscall.UTF16PtrFromString(args)
	}
	var dirPtr *uint16
	if strings.TrimSpace(workDir) != "" {
		dirPtr, _ = syscall.UTF16PtrFromString(workDir)
	}
	shell32 := syscall.NewLazyDLL("shell32.dll")
	procShellExecuteW := shell32.NewProc("ShellExecuteW")
	// SW_SHOWNORMAL = 1; return value > 32 means success.
	ret, _, callErr := procShellExecuteW.Call(
		0,
		uintptr(unsafe.Pointer(verbPtr)),
		uintptr(unsafe.Pointer(exePtr)),
		uintptr(unsafe.Pointer(argsPtr)),
		uintptr(unsafe.Pointer(dirPtr)),
		1,
	)
	if ret > 32 {
		return nil
	}
	if callErr != nil && callErr != syscall.Errno(0) {
		return callErr
	}
	switch ret {
	case 5:
		return syscall.Errno(5)
	case 2:
		return syscall.Errno(2)
	case 3:
		return syscall.Errno(3)
	case 1223:
		return syscall.Errno(1223)
	default:
		return fmt.Errorf("ShellExecuteW 返回错误码 %d", ret)
	}
}

func splitLaunchArgs(raw string) []string {
	var args []string
	var cur strings.Builder
	inQuote := false
	var quoteChar rune
	for _, r := range raw {
		switch {
		case inQuote:
			if r == quoteChar {
				inQuote = false
			} else {
				cur.WriteRune(r)
			}
		case r == '"' || r == '\'':
			inQuote = true
			quoteChar = r
		case r == ' ' || r == '\t' || r == '\r' || r == '\n':
			if cur.Len() > 0 {
				args = append(args, cur.String())
				cur.Reset()
			}
		default:
			cur.WriteRune(r)
		}
	}
	if cur.Len() > 0 {
		args = append(args, cur.String())
	}
	return args
}

func friendlyLaunchError(title string, err error) error {
	var errno syscall.Errno
	if errors.As(err, &errno) {
		switch errno {
		case 1223:
			return fmt.Errorf("已取消管理员授权，「%s」未启动", title)
		case 2, 3:
			return fmt.Errorf("未找到「%s」的可执行文件，请检查路径或重新扫描游戏库", title)
		case 5:
			return fmt.Errorf("没有权限启动「%s」，请尝试以管理员身份运行 HeliosHub", title)
		case 740:
			return fmt.Errorf("「%s」需要管理员权限，请在系统 UAC 弹窗中点击「是」", title)
		}
	}
	lower := strings.ToLower(err.Error())
	if strings.Contains(lower, "elevation") {
		return fmt.Errorf("「%s」需要管理员权限，请在系统 UAC 弹窗中点击「是」", title)
	}
	return fmt.Errorf("无法启动「%s」：%s", title, err.Error())
}

func (w *Watcher) captureBaseline(settings model.AppSettings, game model.Game) (*model.SystemBaseline, error) {
	disp, err := w.display.GetDisplay(settings.TargetDisplayID)
	if err != nil {
		return nil, err
	}
	planGUID := ""
	if active, err := w.power.GetActivePlan(); err == nil {
		planGUID = active.GUID
	}
	var globalAutoHDRPtr *bool
	if val, err := display.GetGlobalAutoHDR(); err == nil {
		v := val
		globalAutoHDRPtr = &v
	}
	return &model.SystemBaseline{
		DisplayID:     disp.DeviceName,
		HDREnabled:    disp.HDREnabled,
		GlobalAutoHDR: globalAutoHDRPtr,
		RefreshRate:   disp.RefreshRate,
		Width:         disp.Width,
		Height:        disp.Height,
		PowerPlanGUID: planGUID,
		CapturedAt:    time.Now().UTC(),
		GameID:        game.ID,
		GameTitle:     game.Title,
	}, nil
}

func (w *Watcher) resolveEffectiveRule(settings model.AppSettings, game model.Game) (enableHDR *bool, explicit bool, refreshHz int, powerPlan string) {
	presets, _ := w.store.ListPresets()
	var matched *model.Preset
	for i := range presets {
		if presets[i].ID == game.PresetID {
			matched = &presets[i]
			break
		}
	}
	if matched != nil {
		v := matched.HDREnabled || matched.AutoHDR
		enableHDR = &v
		explicit = true
		refreshHz = matched.RefreshRate
		powerPlan = matched.PowerPlan
	} else if settings.GlobalAutoHDR && (game.HDRSupport == "HDR" || game.HDRSupport == "Auto HDR") {
		v := true
		enableHDR = &v
	}

	// Per-game quick overrides take priority over preset and global auto-HDR toggle.
	if game.AutoHDREnabled != nil {
		enableHDR = game.AutoHDREnabled
		explicit = true
	}
	if game.TargetRefresh > 0 {
		refreshHz = game.TargetRefresh
	}
	if strings.TrimSpace(game.TargetPower) != "" {
		powerPlan = game.TargetPower
	}
	if powerPlan == "" && strings.TrimSpace(settings.AutoSwitchPowerPlan) != "" {
		powerPlan = settings.AutoSwitchPowerPlan
	}
	return enableHDR, explicit, refreshHz, powerPlan
}

func (w *Watcher) applyAutomation(settings model.AppSettings, game model.Game, displayID string) {
	enableHDR, explicit, refreshHz, powerPlan := w.resolveEffectiveRule(settings, game)
	if enableHDR != nil && (explicit || settings.GlobalAutoHDR) {
		_ = w.display.SetHDR(displayID, *enableHDR)
		if *enableHDR && game.HDRSupport == "Auto HDR" {
			_ = display.SetGlobalAutoHDR(true)
			_ = display.SetAppAutoHDR(game.Executable, true)
		}
	}
	if settings.AutoRefreshRateMatching && refreshHz > 0 {
		_ = w.display.SetRefreshRate(displayID, refreshHz)
	}
	if strings.TrimSpace(powerPlan) != "" {
		_, _ = w.power.SetPlanByName(powerPlan)
	}
}

func (w *Watcher) restoreBaseline(b *model.SystemBaseline) error {
	if b == nil {
		return nil
	}
	var firstErr error
	if err := w.display.SetHDR(b.DisplayID, b.HDREnabled); err != nil {
		firstErr = err
	}
	if b.GlobalAutoHDR != nil {
		if err := display.SetGlobalAutoHDR(*b.GlobalAutoHDR); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if b.RefreshRate > 0 {
		if err := w.display.SetRefreshRate(b.DisplayID, b.RefreshRate); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if b.PowerPlanGUID != "" {
		if err := w.power.SetActivePlan(b.PowerPlanGUID); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func (w *Watcher) monitorGameExit(game model.Game, settings model.AppSettings) {
	procName := strings.ToLower(strings.TrimSpace(game.ProcessName))
	if procName == "" && game.Executable != "" {
		procName = strings.ToLower(filepath.Base(game.Executable))
	}

	// Give launcher-wrapped games up to 25s to spawn their real process.
	seenRunning := false
	startWait := time.Now()
	for time.Since(startWait) < 25*time.Second {
		if procName != "" && isProcessRunning(procName) {
			seenRunning = true
			break
		}
		time.Sleep(1500 * time.Millisecond)
	}

	if seenRunning {
		for {
			time.Sleep(2 * time.Second)
			if !isProcessRunning(procName) {
				delay := settings.ExitRestoreDelaySec
				if delay <= 0 {
					delay = 3
				}
				time.Sleep(time.Duration(delay) * time.Second)
				if !isProcessRunning(procName) {
					break
				}
			}
		}
	} else {
		// If we couldn't track a child process name, wait a short grace period and keep state until user exits.
		return
	}

	w.finishSession(game, settings)
}

func (w *Watcher) finishSession(game model.Game, settings model.AppSettings) {
	w.mu.Lock()
	b := w.baseline
	started := w.startedAt
	if w.activeGameID == game.ID {
		w.activeGameID = ""
		w.baseline = nil
	}
	w.mu.Unlock()

	if !started.IsZero() {
		addHours := time.Since(started).Hours()
		_ = w.store.RecordSessionUpdate(game.ID, started, addHours)
	}
	if settings.RestoreStateOnExit && b != nil {
		_ = w.restoreBaseline(b)
	}
	_ = w.store.SaveBaseline(nil)

	if w.onEvent != nil {
		w.onEvent(game.ID, false, fmt.Sprintf("%s 已退出，已恢复系统状态", game.Title))
	}
}

func (w *Watcher) hookLoop() {
	ticker := time.NewTicker(4 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-w.stopCh:
			return
		case <-ticker.C:
			settings, err := w.store.GetSettings()
			if err != nil || !settings.ProcessMonitoringHook {
				continue
			}
			if w.ActiveGameID() != "" {
				continue
			}
			games, err := w.store.ListGames()
			if err != nil || len(games) == 0 {
				continue
			}
			running := listRunningProcessNames()
			for _, g := range games {
				pn := strings.ToLower(strings.TrimSpace(g.ProcessName))
				if pn == "" && g.Executable != "" {
					pn = strings.ToLower(filepath.Base(g.Executable))
				}
				if pn == "" {
					continue
				}
				if _, ok := running[pn]; ok {
					baseline, err := w.captureBaseline(settings, g)
					if err == nil && baseline != nil {
						w.mu.Lock()
						w.activeGameID = g.ID
						w.startedAt = time.Now()
						w.baseline = baseline
						w.mu.Unlock()
						_ = w.store.SaveBaseline(baseline)
						w.applyAutomation(settings, g, baseline.DisplayID)
						if w.onEvent != nil {
							w.onEvent(g.ID, true, fmt.Sprintf("检测到外部启动：%s", g.Title))
						}
						go w.monitorGameExit(g, settings)
					}
					break
				}
			}
		}
	}
}

// --- Windows Process Snapshot ---

var (
	kernel32                 = syscall.NewLazyDLL("kernel32.dll")
	procCreateToolhelp32Snap = kernel32.NewProc("CreateToolhelp32Snapshot")
	procProcess32FirstW      = kernel32.NewProc("Process32FirstW")
	procProcess32NextW       = kernel32.NewProc("Process32NextW")
	procCloseHandle          = kernel32.NewProc("CloseHandle")
)

const th32csSnapProcess = 0x00000002

type processEntry32W struct {
	Size              uint32
	CntUsage          uint32
	ProcessID         uint32
	DefaultHeapID     uintptr
	ModuleID          uint32
	CntThreads        uint32
	ParentProcessID   uint32
	PriClassBase      int32
	Flags             uint32
	ExeFile           [260]uint16
}

func listRunningProcessNames() map[string]struct{} {
	out := make(map[string]struct{})
	h, _, _ := procCreateToolhelp32Snap.Call(uintptr(th32csSnapProcess), 0)
	if h == uintptr(syscall.InvalidHandle) || h == 0 {
		return out
	}
	defer procCloseHandle.Call(h)

	var pe processEntry32W
	pe.Size = uint32(unsafe.Sizeof(pe))
	ok, _, _ := procProcess32FirstW.Call(h, uintptr(unsafe.Pointer(&pe)))
	for ok != 0 {
		name := strings.ToLower(syscall.UTF16ToString(pe.ExeFile[:]))
		if name != "" {
			out[name] = struct{}{}
		}
		ok, _, _ = procProcess32NextW.Call(h, uintptr(unsafe.Pointer(&pe)))
	}
	return out
}

func isProcessRunning(name string) bool {
	if name == "" {
		return false
	}
	_, ok := listRunningProcessNames()[strings.ToLower(name)]
	return ok
}
