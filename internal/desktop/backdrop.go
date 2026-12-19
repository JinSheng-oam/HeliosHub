package desktop

import (
	"syscall"
	"unsafe"
)

var (
	dwmapi                        = syscall.NewLazyDLL("dwmapi.dll")
	procDwmSetWindowAttribute     = dwmapi.NewProc("DwmSetWindowAttribute")
	procDwmExtendFrameIntoClient  = dwmapi.NewProc("DwmExtendFrameIntoClientArea")
	procSetWindowCompositionAttr  = user32.NewProc("SetWindowCompositionAttribute")
)

const (
	dwmwaUseImmersiveDarkMode   = 20
	dwmwaWindowCornerPreference = 33
	dwmwaSystemBackdropType     = 38

	dwmCornerRound = 2 // DWMWCP_ROUND

	dwmBackdropNone      = 1 // DWMSBT_NONE
	dwmBackdropMica      = 2 // DWMSBT_MAINWINDOW
	dwmBackdropAcrylic   = 3 // DWMSBT_TRANSIENTWINDOW

	wcaAccentPolicy               = 19
	accentDisabled                = 0
	accentEnableBlurBehind        = 3
	accentEnableAcrylicBlurBehind = 4
)

type dwmMargins struct {
	Left   int32
	Right  int32
	Top    int32
	Bottom int32
}

type accentPolicy struct {
	AccentState   uint32
	AccentFlags   uint32
	GradientColor uint32
	AnimationId   uint32
}

type windowCompositionAttribData struct {
	Attrib uint32
	PvData unsafe.Pointer
	CbData uintptr
}

// ApplyWindowBackdrop dynamically configures Windows 11 DWM Mica/Acrylic translucency
// (with a Windows 10/older-build SetWindowCompositionAttribute fallback).
func ApplyWindowBackdrop(hwnd uintptr, enabled bool, style string) error {
	if hwnd == 0 {
		return nil
	}

	// Keep immersive light mode so frosted glass stays luminous and matches the light UI.
	var darkMode int32 = 0
	_, _, _ = procDwmSetWindowAttribute.Call(
		hwnd,
		dwmwaUseImmersiveDarkMode,
		uintptr(unsafe.Pointer(&darkMode)),
		unsafe.Sizeof(darkMode),
	)

	// Request rounded window corners on Windows 11.
	var cornerPref int32 = dwmCornerRound
	_, _, _ = procDwmSetWindowAttribute.Call(
		hwnd,
		dwmwaWindowCornerPreference,
		uintptr(unsafe.Pointer(&cornerPref)),
		unsafe.Sizeof(cornerPref),
	)

	if !enabled {
		var none int32 = dwmBackdropNone
		hr, _, _ := procDwmSetWindowAttribute.Call(
			hwnd,
			dwmwaSystemBackdropType,
			uintptr(unsafe.Pointer(&none)),
			unsafe.Sizeof(none),
		)
		if hr != 0 && procSetWindowCompositionAttr.Find() == nil {
			accent := accentPolicy{AccentState: accentDisabled}
			data := windowCompositionAttribData{
				Attrib: wcaAccentPolicy,
				PvData: unsafe.Pointer(&accent),
				CbData: unsafe.Sizeof(accent),
			}
			_, _, _ = procSetWindowCompositionAttr.Call(hwnd, uintptr(unsafe.Pointer(&data)))
		}
		return nil
	}

	// Use 1px margins (matching Wails v3) instead of -1: keeps Win11 rounded corners,
	// shadow, and DWM backdrop without rendering ghost native caption buttons.
	margins := dwmMargins{Left: 1, Right: 1, Top: 1, Bottom: 1}
	_, _, _ = procDwmExtendFrameIntoClient.Call(hwnd, uintptr(unsafe.Pointer(&margins)))

	var backdrop int32 = dwmBackdropAcrylic
	if style == "mica" {
		backdrop = dwmBackdropMica
	}
	hr, _, _ := procDwmSetWindowAttribute.Call(
		hwnd,
		dwmwaSystemBackdropType,
		uintptr(unsafe.Pointer(&backdrop)),
		unsafe.Sizeof(backdrop),
	)

	// Fallback for Windows 10 / Windows 11 21H2 where DWMWA_SYSTEMBACKDROP_TYPE is unsupported.
	if hr != 0 && procSetWindowCompositionAttr.Find() == nil {
		state := uint32(accentEnableBlurBehind)
		var tint uint32 = 0
		if style != "mica" {
			state = accentEnableAcrylicBlurBehind
			// ABGR: alpha=0x88 (semi-translucent), RGB=0xF8F7F4 (soft warm white)
			tint = 0x88F4F7F8
		}
		accent := accentPolicy{
			AccentState:   state,
			AccentFlags:   2,
			GradientColor: tint,
		}
		data := windowCompositionAttribData{
			Attrib: wcaAccentPolicy,
			PvData: unsafe.Pointer(&accent),
			CbData: unsafe.Sizeof(accent),
		}
		_, _, _ = procSetWindowCompositionAttr.Call(hwnd, uintptr(unsafe.Pointer(&data)))
	}
	return nil
}
