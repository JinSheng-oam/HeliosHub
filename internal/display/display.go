package display

import (
	"fmt"
	"os/exec"
	"sort"
	"strings"
	"syscall"
	"unsafe"

	"github.com/JinSheng-oam/HeliosHub/internal/model"
)

// Manager abstracts display enumeration, HDR toggling, and refresh rate control.
type Manager interface {
	ListDisplays() ([]model.DisplayInfo, error)
	GetDisplay(id string) (model.DisplayInfo, error)
	SetHDR(displayID string, enable bool) error
	SetRefreshRate(displayID string, refreshHz int) error
	SetMode(displayID string, width, height, refreshHz int) error
	SetSDRWhiteLevel(displayID string, nits int) error
	OpenHDRCalibration() error
	IdentifyDisplays() error
}

// WindowsManager uses Win32 DisplayConfig (CCD) and EnumDisplaySettings/ChangeDisplaySettingsEx.
type WindowsManager struct{}

// NewManager creates a Windows display manager.
func NewManager() Manager {
	return &WindowsManager{}
}

var (
	user32                        = syscall.NewLazyDLL("user32.dll")
	procGetDisplayConfigSizes     = user32.NewProc("GetDisplayConfigBufferSizes")
	procQueryDisplayConfig        = user32.NewProc("QueryDisplayConfig")
	procDisplayConfigGetDevInfo   = user32.NewProc("DisplayConfigGetDeviceInfo")
	procDisplayConfigSetDevInfo   = user32.NewProc("DisplayConfigSetDeviceInfo")
	procEnumDisplaySettingsW      = user32.NewProc("EnumDisplaySettingsW")
	procChangeDisplaySettingsExW  = user32.NewProc("ChangeDisplaySettingsExW")
	procEnumDisplayDevicesW       = user32.NewProc("EnumDisplayDevicesW")
)

const (
	qdcOnlyActivePaths = 0x00000002

	dcGetSourceName           = 1
	dcGetTargetName           = 2
	dcGetAdvancedColorInfo    = 9
	dcSetAdvancedColorState   = 10
	dcGetSDRWhiteLevel        = 11
	dcSetSDRWhiteLevel        = 12 // unsupported on many public builds; handled gracefully
	dcGetAdvancedColorInfo2   = 15 // Win11 24H2+ (Build 26100+)
	dcSetHDRState             = 16 // Win11 24H2+ (Build 26100+)

	enumCurrentSettings       = 0xFFFFFFFF
	displayDevicePrimary      = 0x00000004
	dmPelsWidth               = 0x00080000
	dmPelsHeight              = 0x00100000
	dmDisplayFrequency        = 0x00400000
	cdsUpdateregistry         = 0x00000001
	dispChangeSuccessful      = 0
)

type luid struct {
	LowPart  uint32
	HighPart int32
}

type displayConfigRational struct {
	Numerator   uint32
	Denominator uint32
}

type displayConfigPathSourceInfo struct {
	AdapterID   luid
	ID          uint32
	ModeInfoIdx uint32
	StatusFlags uint32
}

type displayConfigPathTargetInfo struct {
	AdapterID        luid
	ID               uint32
	ModeInfoIdx      uint32
	OutputTechnology uint32
	Rotation         uint32
	Scaling          uint32
	RefreshRate      displayConfigRational
	ScanLineOrdering uint32
	TargetAvailable  int32
	StatusFlags      uint32
}

type displayConfigPathInfo struct {
	SourceInfo displayConfigPathSourceInfo
	TargetInfo displayConfigPathTargetInfo
	Flags      uint32
}

type displayConfigModeInfo struct {
	InfoType    uint32
	ID          uint32
	AdapterID   luid
	ModeInfo    [48]byte
}

type displayConfigDeviceInfoHeader struct {
	Type      uint32
	Size      uint32
	AdapterID luid
	ID        uint32
}

type displayConfigSourceDeviceName struct {
	Header           displayConfigDeviceInfoHeader
	ViewGdiDeviceName [32]uint16
}

type displayConfigTargetDeviceName struct {
	Header                displayConfigDeviceInfoHeader
	Flags                 uint32
	OutputTechnology      uint32
	EdidManufactureID     uint16
	EdidProductCodeID     uint16
	ConnectorInstance     uint32
	MonitorFriendlyName   [64]uint16
	MonitorDevicePath     [128]uint16
}

type displayConfigGetAdvancedColorInfo struct {
	Header               displayConfigDeviceInfoHeader
	Value                uint32 // bit0=supported, bit1=enabled, bit2=wideColorEnforced, bit3=forceDisabled
	ColorEncoding        uint32 // 0=RGB, 1=YCBCR444, 2=YCBCR422, 3=YCBCR420, 4=INTENSITY
	BitsPerColorChannel  uint32
}

type displayConfigGetAdvancedColorInfo2 struct {
	Header              displayConfigDeviceInfoHeader
	Value               uint32 // bit0=advSupported, bit1=advActive, bit4=hdrSupported, bit5=hdrUserEnabled, bit6=wcgSupported, bit7=wcgUserEnabled
	ColorEncoding       uint32
	BitsPerColorChannel uint32
	ActiveColorMode     uint32 // 0=SDR, 1=WCG, 2=HDR
}

type displayConfigSetAdvancedColorState struct {
	Header displayConfigDeviceInfoHeader
	Value  uint32 // bit0=enableAdvancedColor (legacy) / enableHdr (v2)
}

type displayConfigSDRWhiteLevel struct {
	Header        displayConfigDeviceInfoHeader
	SDRWhiteLevel uint32 // 1000 = 80 nits, scale 1000/80 = 12.5 per nit
}

type devModeW struct {
	DmDeviceName       [32]uint16
	DmSpecVersion      uint16
	DmDriverVersion    uint16
	DmSize             uint16
	DmDriverExtra      uint16
	DmFields           uint32
	DmPositionX        int32
	DmPositionY        int32
	DmDisplayOrientation uint32
	DmDisplayFixedOutput uint32
	DmColor            int16
	DmDuplex           int16
	DmYResolution      int16
	DmTTOption         int16
	DmCollate          int16
	DmFormName         [32]uint16
	DmLogPixels        uint16
	DmBitsPerPel       uint32
	DmPelsWidth        uint32
	DmPelsHeight       uint32
	DmDisplayFlags     uint32
	DmDisplayFrequency uint32
	DmICMMethod        uint32
	DmICMIntent        uint32
	DmMediaType        uint32
	DmDitherType       uint32
	DmReserved1        uint32
	DmReserved2        uint32
	DmPanningWidth     uint32
	DmPanningHeight    uint32
}

type displayDeviceW struct {
	Cb           uint32
	DeviceName   [32]uint16
	DeviceString [128]uint16
	StateFlags   uint32
	DeviceID     [128]uint16
	DeviceKey    [128]uint16
}

type ccdPath struct {
	sourceAdapter luid
	sourceID      uint32
	targetAdapter luid
	targetID      uint32
	deviceName    string
	friendlyName  string
}

func queryActivePaths() ([]ccdPath, error) {
	var numPaths, numModes uint32
	ret, _, _ := procGetDisplayConfigSizes.Call(
		uintptr(qdcOnlyActivePaths),
		uintptr(unsafe.Pointer(&numPaths)),
		uintptr(unsafe.Pointer(&numModes)),
	)
	if ret != 0 {
		return nil, fmt.Errorf("GetDisplayConfigBufferSizes failed: code %d", ret)
	}
	if numPaths == 0 {
		return nil, fmt.Errorf("no active display paths found")
	}

	paths := make([]displayConfigPathInfo, numPaths)
	modes := make([]displayConfigModeInfo, numModes)
	ret, _, _ = procQueryDisplayConfig.Call(
		uintptr(qdcOnlyActivePaths),
		uintptr(unsafe.Pointer(&numPaths)),
		uintptr(unsafe.Pointer(&paths[0])),
		uintptr(unsafe.Pointer(&numModes)),
		uintptr(unsafe.Pointer(&modes[0])),
		0,
	)
	if ret != 0 {
		return nil, fmt.Errorf("QueryDisplayConfig failed: code %d", ret)
	}

	result := make([]ccdPath, 0, numPaths)
	for i := uint32(0); i < numPaths; i++ {
		p := paths[i]
		src := displayConfigSourceDeviceName{
			Header: displayConfigDeviceInfoHeader{
				Type:      dcGetSourceName,
				Size:      uint32(unsafe.Sizeof(displayConfigSourceDeviceName{})),
				AdapterID: p.SourceInfo.AdapterID,
				ID:        p.SourceInfo.ID,
			},
		}
		procDisplayConfigGetDevInfo.Call(uintptr(unsafe.Pointer(&src)))
		gdiName := syscall.UTF16ToString(src.ViewGdiDeviceName[:])

		tgt := displayConfigTargetDeviceName{
			Header: displayConfigDeviceInfoHeader{
				Type:      dcGetTargetName,
				Size:      uint32(unsafe.Sizeof(displayConfigTargetDeviceName{})),
				AdapterID: p.TargetInfo.AdapterID,
				ID:        p.TargetInfo.ID,
			},
		}
		procDisplayConfigGetDevInfo.Call(uintptr(unsafe.Pointer(&tgt)))
		friendly := strings.TrimSpace(syscall.UTF16ToString(tgt.MonitorFriendlyName[:]))
		if friendly == "" {
			friendly = gdiName
		}

		result = append(result, ccdPath{
			sourceAdapter: p.SourceInfo.AdapterID,
			sourceID:      p.SourceInfo.ID,
			targetAdapter: p.TargetInfo.AdapterID,
			targetID:      p.TargetInfo.ID,
			deviceName:    gdiName,
			friendlyName:  friendly,
		})
	}
	return result, nil
}

func primaryDeviceName() string {
	for i := uint32(0); i < 16; i++ {
		var dd displayDeviceW
		dd.Cb = uint32(unsafe.Sizeof(dd))
		ok, _, _ := procEnumDisplayDevicesW.Call(0, uintptr(i), uintptr(unsafe.Pointer(&dd)), 0)
		if ok == 0 {
			break
		}
		if dd.StateFlags&displayDevicePrimary != 0 {
			return syscall.UTF16ToString(dd.DeviceName[:])
		}
	}
	return ""
}

func colorEncodingName(code uint32) string {
	switch code {
	case 0:
		return "RGB"
	case 1:
		return "YCbCr 4:4:4"
	case 2:
		return "YCbCr 4:2:2"
	case 3:
		return "YCbCr 4:2:0"
	default:
		return "RGB"
	}
}

func getCurrentAndSupportedModes(deviceName string) (width, height, hz int, modes []model.DisplayMode, rates []int) {
	namePtr, err := syscall.UTF16PtrFromString(deviceName)
	if err != nil {
		return 0, 0, 0, nil, nil
	}

	var cur devModeW
	cur.DmSize = uint16(unsafe.Sizeof(cur))
	if ok, _, _ := procEnumDisplaySettingsW.Call(uintptr(unsafe.Pointer(namePtr)), uintptr(enumCurrentSettings), uintptr(unsafe.Pointer(&cur))); ok != 0 {
		width = int(cur.DmPelsWidth)
		height = int(cur.DmPelsHeight)
		hz = int(cur.DmDisplayFrequency)
	}

	modeSet := make(map[model.DisplayMode]struct{})
	rateSet := make(map[int]struct{})
	for i := uint32(0); i < 2048; i++ {
		var dm devModeW
		dm.DmSize = uint16(unsafe.Sizeof(dm))
		if ok, _, _ := procEnumDisplaySettingsW.Call(uintptr(unsafe.Pointer(namePtr)), uintptr(i), uintptr(unsafe.Pointer(&dm))); ok == 0 {
			break
		}
		m := model.DisplayMode{
			Width:       int(dm.DmPelsWidth),
			Height:      int(dm.DmPelsHeight),
			RefreshRate: int(dm.DmDisplayFrequency),
		}
		if m.Width >= 800 && m.Height >= 600 && m.RefreshRate > 0 {
			modeSet[m] = struct{}{}
			if m.Width == width && m.Height == height {
				rateSet[m.RefreshRate] = struct{}{}
			}
		}
	}

	for m := range modeSet {
		modes = append(modes, m)
	}
	sort.Slice(modes, func(i, j int) bool {
		if modes[i].Width != modes[j].Width {
			return modes[i].Width > modes[j].Width
		}
		if modes[i].Height != modes[j].Height {
			return modes[i].Height > modes[j].Height
		}
		return modes[i].RefreshRate > modes[j].RefreshRate
	})

	for r := range rateSet {
		rates = append(rates, r)
	}
	sort.Ints(rates)
	return width, height, hz, modes, rates
}

// ListDisplays returns metadata and HDR status for all active monitors.
func (w *WindowsManager) ListDisplays() ([]model.DisplayInfo, error) {
	paths, err := queryActivePaths()
	if err != nil {
		return nil, err
	}
	primary := primaryDeviceName()
	displays := make([]model.DisplayInfo, 0, len(paths))

	for idx, p := range paths {
		width, height, hz, modes, rates := getCurrentAndSupportedModes(p.deviceName)
		if len(rates) == 0 && hz > 0 {
			rates = []int{hz}
		}

		hdrSupported := false
		hdrEnabled := false
		bits := 8
		encoding := "RGB"

		// Prefer Win11 24H2+ GET_ADVANCED_COLOR_INFO_2 (distinguishes HDR vs WCG/ACM accurately).
		adv2 := displayConfigGetAdvancedColorInfo2{
			Header: displayConfigDeviceInfoHeader{
				Type:      dcGetAdvancedColorInfo2,
				Size:      uint32(unsafe.Sizeof(displayConfigGetAdvancedColorInfo2{})),
				AdapterID: p.targetAdapter,
				ID:        p.targetID,
			},
		}
		if adv2Ret, _, _ := procDisplayConfigGetDevInfo.Call(uintptr(unsafe.Pointer(&adv2))); adv2Ret == 0 {
			hdrSupported = (adv2.Value & 0x10) != 0
			hdrEnabled = adv2.ActiveColorMode == 2 || (adv2.Value&0x20) != 0
			if adv2.BitsPerColorChannel > 0 {
				bits = int(adv2.BitsPerColorChannel)
			}
			encoding = colorEncodingName(adv2.ColorEncoding)
		} else {
			adv := displayConfigGetAdvancedColorInfo{
				Header: displayConfigDeviceInfoHeader{
					Type:      dcGetAdvancedColorInfo,
					Size:      uint32(unsafe.Sizeof(displayConfigGetAdvancedColorInfo{})),
					AdapterID: p.targetAdapter,
					ID:        p.targetID,
				},
			}
			if advRet, _, _ := procDisplayConfigGetDevInfo.Call(uintptr(unsafe.Pointer(&adv))); advRet == 0 {
				hdrSupported = (adv.Value & 0x1) != 0
				hdrEnabled = (adv.Value & 0x2) != 0
				if adv.BitsPerColorChannel > 0 {
					bits = int(adv.BitsPerColorChannel)
				}
				encoding = colorEncodingName(adv.ColorEncoding)
			}
		}

		sdrWhiteNits := 80
		sdr := displayConfigSDRWhiteLevel{
			Header: displayConfigDeviceInfoHeader{
				Type:      dcGetSDRWhiteLevel,
				Size:      uint32(unsafe.Sizeof(displayConfigSDRWhiteLevel{})),
				AdapterID: p.targetAdapter,
				ID:        p.targetID,
			},
		}
		if ret, _, _ := procDisplayConfigGetDevInfo.Call(uintptr(unsafe.Pointer(&sdr))); ret == 0 && sdr.SDRWhiteLevel > 0 {
			sdrWhiteNits = int((float64(sdr.SDRWhiteLevel) / 1000.0) * 80.0)
		}

		colorSpace := "sRGB"
		peakNits := 0
		if hdrEnabled {
			colorSpace = "BT.2020 / HDR10"
		} else if hdrSupported {
			colorSpace = "sRGB (HDR Ready)"
		}

		isPrimary := strings.EqualFold(p.deviceName, primary) || (primary == "" && idx == 0)
		name := fmt.Sprintf("Display %d", idx+1)
		if isPrimary {
			name = fmt.Sprintf("Display %d (Primary)", idx+1)
		}

		displays = append(displays, model.DisplayInfo{
			ID:             p.deviceName,
			Index:          idx + 1,
			Name:           name,
			FriendlyName:   p.friendlyName,
			DeviceName:     p.deviceName,
			IsPrimary:      isPrimary,
			Width:          width,
			Height:         height,
			RefreshRate:    hz,
			BitsPerColor:   bits,
			ColorFormat:    fmt.Sprintf("%s %d-bit", encoding, bits),
			ColorSpace:     colorSpace,
			PeakNits:       peakNits,
			SDRWhiteNits:   sdrWhiteNits,
			HDRSupported:   hdrSupported,
			HDREnabled:     hdrEnabled,
			SupportedModes: modes,
			AvailableRates: rates,
		})
	}

	sort.Slice(displays, func(i, j int) bool {
		if displays[i].IsPrimary != displays[j].IsPrimary {
			return displays[i].IsPrimary
		}
		return displays[i].Index < displays[j].Index
	})
	for i := range displays {
		displays[i].Index = i + 1
		if displays[i].IsPrimary {
			displays[i].Name = fmt.Sprintf("Display %d (Primary)", i+1)
		} else {
			displays[i].Name = fmt.Sprintf("Display %d", i+1)
		}
	}
	return displays, nil
}

// GetDisplay returns a single display by ID (or primary if empty).
func (w *WindowsManager) GetDisplay(id string) (model.DisplayInfo, error) {
	displays, err := w.ListDisplays()
	if err != nil {
		return model.DisplayInfo{}, err
	}
	if len(displays) == 0 {
		return model.DisplayInfo{}, fmt.Errorf("no displays detected")
	}
	if id == "" {
		return displays[0], nil
	}
	for _, d := range displays {
		if strings.EqualFold(d.ID, id) || strings.EqualFold(d.DeviceName, id) {
			return d, nil
		}
	}
	return displays[0], nil
}

func findPath(displayID string) (ccdPath, error) {
	paths, err := queryActivePaths()
	if err != nil {
		return ccdPath{}, err
	}
	if displayID == "" {
		primary := primaryDeviceName()
		for _, p := range paths {
			if strings.EqualFold(p.deviceName, primary) {
				return p, nil
			}
		}
		return paths[0], nil
	}
	for _, p := range paths {
		if strings.EqualFold(p.deviceName, displayID) {
			return p, nil
		}
	}
	return paths[0], nil
}

// SetHDR toggles HDR on the target display.
// Uses Win11 24H2+ DISPLAYCONFIG_DEVICE_INFO_SET_HDR_STATE (16) first, with legacy fallback (10).
func (w *WindowsManager) SetHDR(displayID string, enable bool) error {
	p, err := findPath(displayID)
	if err != nil {
		return err
	}
	val := uint32(0)
	if enable {
		val = 1
	}

	// Win11 24H2+ / 26H1 exact HDR toggle API
	setHDR := displayConfigSetAdvancedColorState{
		Header: displayConfigDeviceInfoHeader{
			Type:      dcSetHDRState,
			Size:      uint32(unsafe.Sizeof(displayConfigSetAdvancedColorState{})),
			AdapterID: p.targetAdapter,
			ID:        p.targetID,
		},
		Value: val,
	}
	if ret, _, _ := procDisplayConfigSetDevInfo.Call(uintptr(unsafe.Pointer(&setHDR))); ret == 0 {
		return nil
	} else if ret != 87 { // 87 = ERROR_INVALID_PARAMETER (older OS -> fall through)
		return fmt.Errorf("切换 HDR 失败（%s，Windows 错误码 %d）", p.deviceName, ret)
	}

	// Fallback for Windows 10 / Windows 11 < 24H2
	set := displayConfigSetAdvancedColorState{
		Header: displayConfigDeviceInfoHeader{
			Type:      dcSetAdvancedColorState,
			Size:      uint32(unsafe.Sizeof(displayConfigSetAdvancedColorState{})),
			AdapterID: p.targetAdapter,
			ID:        p.targetID,
		},
		Value: val,
	}
	ret, _, _ := procDisplayConfigSetDevInfo.Call(uintptr(unsafe.Pointer(&set)))
	if ret != 0 {
		return fmt.Errorf("切换 HDR 失败（%s，Windows 错误码 %d）", p.deviceName, ret)
	}
	return nil
}

// SetRefreshRate switches the refresh rate on the target display while preserving resolution.
func (w *WindowsManager) SetRefreshRate(displayID string, refreshHz int) error {
	if refreshHz <= 0 {
		return nil
	}
	d, err := w.GetDisplay(displayID)
	if err != nil {
		return err
	}
	return w.SetMode(d.DeviceName, d.Width, d.Height, refreshHz)
}

// SetMode changes resolution and refresh rate on the target display.
func (w *WindowsManager) SetMode(displayID string, width, height, refreshHz int) error {
	p, err := findPath(displayID)
	if err != nil {
		return err
	}
	namePtr, err := syscall.UTF16PtrFromString(p.deviceName)
	if err != nil {
		return err
	}
	var dm devModeW
	dm.DmSize = uint16(unsafe.Sizeof(dm))
	if ok, _, _ := procEnumDisplaySettingsW.Call(uintptr(unsafe.Pointer(namePtr)), uintptr(enumCurrentSettings), uintptr(unsafe.Pointer(&dm))); ok == 0 {
		return fmt.Errorf("EnumDisplaySettingsW failed for %s", p.deviceName)
	}
	dm.DmFields = 0
	if width > 0 && height > 0 {
		dm.DmPelsWidth = uint32(width)
		dm.DmPelsHeight = uint32(height)
		dm.DmFields |= dmPelsWidth | dmPelsHeight
	}
	if refreshHz > 0 {
		dm.DmDisplayFrequency = uint32(refreshHz)
		dm.DmFields |= dmDisplayFrequency
	}
	if dm.DmFields == 0 {
		return nil
	}
	ret, _, _ := procChangeDisplaySettingsExW.Call(
		uintptr(unsafe.Pointer(namePtr)),
		uintptr(unsafe.Pointer(&dm)),
		0,
		uintptr(cdsUpdateregistry),
		0,
	)
	if int32(ret) != dispChangeSuccessful {
		return fmt.Errorf("ChangeDisplaySettingsExW failed on %s with code %d", p.deviceName, int32(ret))
	}
	return nil
}

// SetSDRWhiteLevel attempts to set the SDR content brightness level on HDR displays.
// Note: Windows does not expose a fully documented public setter on all builds; callers handle errors gracefully.
func (w *WindowsManager) SetSDRWhiteLevel(displayID string, nits int) error {
	if nits < 80 {
		nits = 80
	}
	if nits > 480 {
		nits = 480
	}
	p, err := findPath(displayID)
	if err != nil {
		return err
	}
	level := uint32((float64(nits) / 80.0) * 1000.0)
	set := displayConfigSDRWhiteLevel{
		Header: displayConfigDeviceInfoHeader{
			Type:      dcSetSDRWhiteLevel,
			Size:      uint32(unsafe.Sizeof(displayConfigSDRWhiteLevel{})),
			AdapterID: p.targetAdapter,
			ID:        p.targetID,
		},
		SDRWhiteLevel: level,
	}
	ret, _, _ := procDisplayConfigSetDevInfo.Call(uintptr(unsafe.Pointer(&set)))
	if ret != 0 {
		return fmt.Errorf("SDR white level API not supported on this Windows build (code %d)", ret)
	}
	return nil
}

// OpenHDRCalibration opens Windows HDR Calibration or falls back to Windows HDR display settings.
func (w *WindowsManager) OpenHDRCalibration() error {
	cmd := exec.Command("cmd", "/c", "start", "", "ms-settings:display-advancedgraphics")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd.Start()
}

// IdentifyDisplays triggers Windows display settings / identification view.
func (w *WindowsManager) IdentifyDisplays() error {
	cmd := exec.Command("cmd", "/c", "start", "", "ms-settings:display")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd.Start()
}
