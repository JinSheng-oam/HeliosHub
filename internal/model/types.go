package model

import "time"

// DisplayMode represents a supported resolution/refresh combination.
type DisplayMode struct {
	Width       int `json:"width"`
	Height      int `json:"height"`
	RefreshRate int `json:"refreshRate"`
}

// DisplayInfo describes a connected monitor and its current HDR/color capabilities.
type DisplayInfo struct {
	ID              string        `json:"id"`
	Index           int           `json:"index"`
	Name            string        `json:"name"`
	FriendlyName    string        `json:"friendlyName"`
	DeviceName      string        `json:"deviceName"` // e.g. \\.\DISPLAY1
	IsPrimary       bool          `json:"isPrimary"`
	Width           int           `json:"width"`
	Height          int           `json:"height"`
	RefreshRate     int           `json:"refreshRate"`
	BitsPerColor    int           `json:"bitsPerColor"`
	ColorFormat     string        `json:"colorFormat"` // e.g. RGB 10-bit
	ColorSpace      string        `json:"colorSpace"`  // e.g. BT.2020 / HDR10 or sRGB
	PeakNits        int           `json:"peakNits"`
	SDRWhiteNits    int           `json:"sdrWhiteNits"`
	HDRSupported    bool          `json:"hdrSupported"`
	HDREnabled      bool          `json:"hdrEnabled"`
	SupportedModes  []DisplayMode `json:"supportedModes"`
	AvailableRates  []int         `json:"availableRates"`
	StatusMessage   string        `json:"statusMessage,omitempty"`
}

// PowerPlan represents a Windows power scheme.
type PowerPlan struct {
	GUID   string `json:"guid"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
}

// Game represents a game entry in the HeliosHub library.
type Game struct {
	ID            string     `json:"id"`
	Title         string     `json:"title"`
	Executable    string     `json:"executable"`
	InstallDir    string     `json:"installDir"`
	LaunchArgs    string     `json:"launchArgs"`
	LaunchURI     string     `json:"launchUri,omitempty"` // e.g. steam://rungameid/123
	Platform      string     `json:"platform"`            // Steam | Epic | Xbox | GOG | Custom
	PlatformAppID string     `json:"platformAppId,omitempty"`
	CoverURL      string     `json:"coverUrl,omitempty"`
	HeroURL       string     `json:"heroUrl,omitempty"`
	IsFavorite    bool       `json:"isFavorite"`
	IsInstalled   bool       `json:"isInstalled"`
	HDRSupport    string     `json:"hdrSupport"` // HDR | Auto HDR | SDR
	PlaytimeHours float64    `json:"playtimeHours"`
	LastPlayedAt  *time.Time `json:"lastPlayedAt,omitempty"`
	ProcessName   string     `json:"processName,omitempty"`
	PresetID      string     `json:"presetId,omitempty"`
	AutoHDREnabled *bool     `json:"autoHdrEnabled,omitempty"`
	TargetRefresh  int       `json:"targetRefresh,omitempty"`
	TargetPower    string    `json:"targetPower,omitempty"`
	IsRunning     bool       `json:"isRunning"`
	CreatedAt     time.Time  `json:"createdAt"`
}

// Preset defines a reusable display/HDR/power automation profile.
type Preset struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Icon           string `json:"icon"` // sun | zap | moon | monitor | sliders
	Description    string `json:"description"`
	IsDefault      bool   `json:"isDefault"`
	IsBuiltin      bool   `json:"isBuiltin"`
	Enabled        bool   `json:"enabled"`
	HDREnabled     bool   `json:"hdrEnabled"`
	AutoHDR        bool   `json:"autoHdr"`
	PeakNits       int    `json:"peakNits"`
	ToneMapping    string `json:"toneMapping"` // HGIG | DTM | Standard
	ColorTempK     int    `json:"colorTempK"`
	BlueLightFilter bool  `json:"blueLightFilter"`
	Resolution     string `json:"resolution"` // e.g. 3840x2160 or "" (keep current)
	RefreshRate    int    `json:"refreshRate"` // 0 = keep current
	PowerPlan      string `json:"powerPlan"`   // Balanced | High Performance | Ultimate Performance
}

// GameAutomation represents a game-to-preset automation link.
type GameAutomation struct {
	ID            string `json:"id"`
	GameID        string `json:"gameId"`
	GameTitle     string `json:"gameTitle"`
	GamePlatform  string `json:"gamePlatform"`
	PresetID      string `json:"presetId"`
	PresetName    string `json:"presetName"`
	Enabled       bool   `json:"enabled"`
	AutoHDR       bool   `json:"autoHdr"`
	HDREnabled    bool   `json:"hdrEnabled"`
	RefreshRate   int    `json:"refreshRate"`
	PowerPlan     string `json:"powerPlan"`
	PeakNits      int    `json:"peakNits"`
}

// PlatformStatus describes an integrated game store/launcher.
type PlatformStatus struct {
	ID           string `json:"id"` // steam | epic | xbox | gog
	Name         string `json:"name"`
	Connected    bool   `json:"connected"`
	GamesFound   int    `json:"gamesFound"`
	AutoSync     bool   `json:"autoSync"`
	SupportsOAuth bool  `json:"supportsOAuth"`
	StatusNote   string `json:"statusNote,omitempty"`
}

// DisplayTuning stores Global Display Tuning slider values and capability info.
type DisplayTuning struct {
	PeakBrightnessNits   int  `json:"peakBrightnessNits"`   // 400..2000
	ColorSaturation      int  `json:"colorSaturation"`      // 0..100
	BlackLevelLift       int  `json:"blackLevelLift"`       // 0..100
	ToneCurveSharpness   int  `json:"toneCurveSharpness"`   // 0..100
	SDRWhiteLevelApplied bool `json:"sdrWhiteLevelApplied"` // true if OS accepted value
	HardwareNote         string `json:"hardwareNote"`
}

// AppSettings holds all user-configurable global preferences.
type AppSettings struct {
	TargetDisplayID           string        `json:"targetDisplayId"`
	GlobalAutoHDR             bool          `json:"globalAutoHdr"`
	RestoreStateOnExit        bool          `json:"restoreStateOnExit"`
	AutoSwitchPowerPlan       string        `json:"autoSwitchPowerPlan"`
	AutoRefreshRateMatching   bool          `json:"autoRefreshRateMatching"`
	ProcessMonitoringHook     bool          `json:"processMonitoringHook"`
	ExitRestoreDelaySec       int           `json:"exitRestoreDelaySec"`
	StartWithWindows          bool          `json:"startWithWindows"`
	MinimizeToTrayOnClose     bool          `json:"minimizeToTrayOnClose"`
	CloseAction               string        `json:"closeAction"` // ask | tray | exit
	ShowDesktopNotifications  bool          `json:"showDesktopNotifications"`
	GlobalHotkeyHDR           string        `json:"globalHotkeyHdr"`
	AppTheme                  string        `json:"appTheme"` // Light (Glassmorphic)
	DesktopBackdrop           bool          `json:"desktopBackdrop"`
	BackdropStyle             string        `json:"backdropStyle"` // acrylic | mica
	ProxyMode                 string        `json:"proxyMode"`     // system | direct | custom
	CustomProxyURL            string        `json:"customProxyUrl"`
	AutoCheckUpdates          bool          `json:"autoCheckUpdates"`
	CustomGameDirectories     []string      `json:"customGameDirectories"`
	PlatformAutoSync          map[string]bool `json:"platformAutoSync"`
	DisplayTuning             DisplayTuning `json:"displayTuning"`
}

// SystemBaseline captures the system state before launching a game so it can be restored.
type SystemBaseline struct {
	DisplayID     string    `json:"displayId"`
	HDREnabled    bool      `json:"hdrEnabled"`
	GlobalAutoHDR *bool     `json:"globalAutoHdr,omitempty"`
	RefreshRate   int       `json:"refreshRate"`
	Width         int       `json:"width"`
	Height        int       `json:"height"`
	PowerPlanGUID string    `json:"powerPlanGuid"`
	CapturedAt    time.Time `json:"capturedAt"`
	GameID        string    `json:"gameId"`
	GameTitle     string    `json:"gameTitle"`
}

// AppStatus is emitted to update the bottom status bar and top HDR pill.
type AppStatus struct {
	CurrentVersion  string `json:"currentVersion,omitempty"`
	Connected       bool   `json:"connected"`
	GamesReady      int    `json:"gamesReady"`
	WindowsHDRState string `json:"windowsHdrState"`
	ActiveGameTitle string `json:"activeGameTitle,omitempty"`
	Scanning        bool   `json:"scanning"`
	ScanMessage     string `json:"scanMessage,omitempty"`
}

// ScanResult reports counts from a library scan.
type ScanResult struct {
	TotalFound int            `json:"totalFound"`
	Added      int            `json:"added"`
	Updated    int            `json:"updated"`
	ByPlatform map[string]int `json:"byPlatform"`
	Message    string         `json:"message"`
}

// UpdateInfo reports GitHub Releases update check status.
type UpdateInfo struct {
	CurrentVersion  string `json:"currentVersion"`
	LatestVersion   string `json:"latestVersion"`
	UpdateAvailable bool   `json:"updateAvailable"`
	ReleaseURL      string `json:"releaseUrl"`
	DownloadURL     string `json:"downloadUrl,omitempty"`
	AssetName       string `json:"assetName,omitempty"`
	AssetSize       int64  `json:"assetSize,omitempty"`
	ReleaseNotes    string `json:"releaseNotes,omitempty"`
	Summary         string `json:"summary"`
	CheckedAt       string `json:"checkedAt"`
	ProxyUsed       string `json:"proxyUsed,omitempty"`
}

// UpdateProgress reports real-time download/extraction status for in-app updates.
type UpdateProgress struct {
	Stage           string  `json:"stage"` // idle | downloading | extracting | ready | error
	Percent         float64 `json:"percent"`
	DownloadedBytes int64   `json:"downloadedBytes"`
	TotalBytes      int64   `json:"totalBytes"`
	SpeedBps        int64   `json:"speedBps"`
	FilePath        string  `json:"filePath,omitempty"`
	Message         string  `json:"message"`
}

// AddGameRequest is passed when manually adding a game.
type AddGameRequest struct {
	Title      string `json:"title"`
	Executable string `json:"executable"`
	LaunchArgs string `json:"launchArgs"`
	Platform   string `json:"platform"`
	HDRSupport string `json:"hdrSupport"`
	CoverURL   string `json:"coverUrl"`
	PresetID   string `json:"presetId"`
}

// UpdateGameRequest is passed to edit an existing game's metadata or quick overrides.
type UpdateGameRequest struct {
	ID             string `json:"id"`
	Title          string `json:"title,omitempty"`
	LaunchArgs     string `json:"launchArgs,omitempty"`
	HDRSupport     string `json:"hdrSupport,omitempty"`
	CoverURL       string `json:"coverUrl,omitempty"`
	ProcessName    string `json:"processName,omitempty"`
	IsFavorite     *bool  `json:"isFavorite,omitempty"`
	PresetID       *string `json:"presetId,omitempty"`
	AutoHDREnabled *bool  `json:"autoHdrEnabled,omitempty"`
	ClearAutoHDR   bool   `json:"clearAutoHdr,omitempty"`
	TargetRefresh  *int   `json:"targetRefresh,omitempty"`
	TargetPower    *string `json:"targetPower,omitempty"`
}
