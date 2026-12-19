package desktop

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/JinSheng-oam/HeliosHub/internal/model"
	"golang.org/x/sys/windows/registry"
)

const (
	// Bump version to 1.2.5
	CurrentVersion = "1.2.5"
	RepoOwner      = "JinSheng-oam"
	RepoName       = "HeliosHub"
	runRegPath     = `Software\Microsoft\Windows\CurrentVersion\Run`
	appRegName     = "HeliosHub"
)

// SetStartWithWindows adds or removes HeliosHub from HKCU Run.
func SetStartWithWindows(enable bool) error {
	k, err := registry.OpenKey(registry.CURRENT_USER, runRegPath, registry.SET_VALUE|registry.QUERY_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if !enable {
		err := k.DeleteValue(appRegName)
		if err == registry.ErrNotExist {
			return nil
		}
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return k.SetStringValue(appRegName, `"`+exe+`"`)
}

// IsStartWithWindows checks whether HeliosHub is configured to run at login.
func IsStartWithWindows() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, runRegPath, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	val, _, err := k.GetStringValue(appRegName)
	return err == nil && strings.TrimSpace(val) != ""
}

// CheckForUpdates checks GitHub Releases for a newer version.
func CheckForUpdates() model.UpdateInfo {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/releases/latest", RepoOwner, RepoName)
	checkedAt := time.Now().Format("2006-01-02 15:04")
	info := model.UpdateInfo{
		CurrentVersion:  "v" + CurrentVersion,
		LatestVersion:   "v" + CurrentVersion,
		UpdateAvailable: false,
		ReleaseURL:      fmt.Sprintf("https://github.com/%s/%s/releases", RepoOwner, RepoName),
		Summary:         "已是最新版本",
		CheckedAt:       checkedAt,
	}

	client := &http.Client{Timeout: 6 * time.Second}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		info.Summary = "无法初始化更新检查"
		return info
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "HeliosHub/"+CurrentVersion)

	resp, err := client.Do(req)
	if err != nil {
		info.Summary = "当前离线或无法访问 GitHub"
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
		TagName string `json:"tag_name"`
		HTMLURL string `json:"html_url"`
		Name    string `json:"name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		info.Summary = "更新响应格式异常"
		return info
	}
	if payload.TagName != "" {
		info.LatestVersion = payload.TagName
		info.ReleaseURL = payload.HTMLURL
		latest := strings.TrimPrefix(strings.ToLower(payload.TagName), "v")
		if latest != strings.ToLower(CurrentVersion) {
			info.UpdateAvailable = true
			info.Summary = fmt.Sprintf("发现新版本 %s", payload.TagName)
		} else {
			info.Summary = "已是最新版本"
		}
	}
	return info
}

// --- Global Hotkey Listener (Windows RegisterHotKey) ---

var (
	user32             = syscall.NewLazyDLL("user32.dll")
	procRegisterHotKey = user32.NewProc("RegisterHotKey")
	procUnregisterHK   = user32.NewProc("UnregisterHotKey")
	procGetMessageW    = user32.NewProc("GetMessageW")
	procPostThreadMsgW = user32.NewProc("PostThreadMessageW")
	kernel32           = syscall.NewLazyDLL("kernel32.dll")
	procGetCurThreadID = kernel32.NewProc("GetCurrentThreadId")
)

const (
	modAlt      = 0x0001
	modControl  = 0x0002
	modShift    = 0x0004
	modWin      = 0x0008
	modNoRepeat = 0x4000
	wmHotkey    = 0x0312
	wmQuit      = 0x0012
	hotkeyID    = 1001
)

type winMsg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	PtX     int32
	PtY     int32
}

// HotkeyManager manages one global HDR toggle hotkey on Windows.
type HotkeyManager struct {
	mu       sync.Mutex
	threadID uint32
	onPress  func()
}

// NewHotkeyManager creates a HotkeyManager.
func NewHotkeyManager(onPress func()) *HotkeyManager {
	return &HotkeyManager{onPress: onPress}
}

// ParseHotkey converts a readable chord like "Win + Alt + H" into Windows modifiers and virtual key code.
func ParseHotkey(chord string) (mods uint32, vk uint32, err error) {
	parts := strings.Split(chord, "+")
	for _, raw := range parts {
		p := strings.ToUpper(strings.TrimSpace(raw))
		switch p {
		case "ALT":
			mods |= modAlt
		case "CTRL", "CONTROL":
			mods |= modControl
		case "SHIFT":
			mods |= modShift
		case "WIN", "SUPER", "META":
			mods |= modWin
		default:
			if len(p) == 1 && p[0] >= 'A' && p[0] <= 'Z' {
				vk = uint32(p[0])
			} else if len(p) == 1 && p[0] >= '0' && p[0] <= '9' {
				vk = uint32(p[0])
			} else if strings.HasPrefix(p, "F") && len(p) <= 3 {
				var n uint32
				if _, scanErr := fmt.Sscanf(p, "F%d", &n); scanErr == nil && n >= 1 && n <= 12 {
					vk = 0x70 + (n - 1)
				}
			}
		}
	}
	if vk == 0 {
		return 0, 0, fmt.Errorf("invalid hotkey chord %q", chord)
	}
	return mods | modNoRepeat, vk, nil
}

// Start registers the given hotkey string in a dedicated Win32 message loop goroutine.
func (h *HotkeyManager) Start(chord string) error {
	h.Stop()
	mods, vk, err := ParseHotkey(chord)
	if err != nil {
		return err
	}
	ready := make(chan error, 1)
	go func() {
		tid, _, _ := procGetCurThreadID.Call()
		h.mu.Lock()
		h.threadID = uint32(tid)
		h.mu.Unlock()

		ok, _, _ := procRegisterHotKey.Call(0, hotkeyID, uintptr(mods), uintptr(vk))
		if ok == 0 {
			ready <- fmt.Errorf("could not register global hotkey %q (may be in use by Windows or another app)", chord)
			return
		}
		ready <- nil
		defer procUnregisterHK.Call(0, hotkeyID)

		var m winMsg
		for {
			ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(ret) <= 0 {
				break
			}
			if m.Message == wmHotkey && m.WParam == hotkeyID && h.onPress != nil {
				go h.onPress()
			}
		}
	}()
	return <-ready
}

// Stop unregisters the active hotkey and ends the message loop.
func (h *HotkeyManager) Stop() {
	h.mu.Lock()
	tid := h.threadID
	h.threadID = 0
	h.mu.Unlock()
	if tid != 0 {
		procPostThreadMsgW.Call(uintptr(tid), wmQuit, 0, 0)
	}
}
