package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/JinSheng-oam/HeliosHub/internal/model"
	_ "modernc.org/sqlite"
)

// Store manages local SQLite persistence for HeliosHub.
type Store struct {
	db *sql.DB
	mu sync.Mutex
}

// DefaultDBPath returns the per-user app data SQLite path.
func DefaultDBPath() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "HeliosHub")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return filepath.Join(dir, "helioshub.db"), nil
}

// Open opens or creates the SQLite database and runs migrations & default seeds.
func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := s.seedDefaults(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

// Close closes the database connection.
func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) migrate() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS games (
			id TEXT PRIMARY KEY,
			title TEXT NOT NULL,
			executable TEXT NOT NULL DEFAULT '',
			install_dir TEXT NOT NULL DEFAULT '',
			launch_args TEXT NOT NULL DEFAULT '',
			launch_uri TEXT NOT NULL DEFAULT '',
			platform TEXT NOT NULL DEFAULT 'Custom',
			platform_app_id TEXT NOT NULL DEFAULT '',
			cover_url TEXT NOT NULL DEFAULT '',
			hero_url TEXT NOT NULL DEFAULT '',
			is_favorite INTEGER NOT NULL DEFAULT 0,
			is_installed INTEGER NOT NULL DEFAULT 1,
			hdr_support TEXT NOT NULL DEFAULT 'Auto HDR',
			playtime_hours REAL NOT NULL DEFAULT 0,
			last_played_at TEXT,
			process_name TEXT NOT NULL DEFAULT '',
			preset_id TEXT NOT NULL DEFAULT '',
			auto_hdr_enabled INTEGER,
			target_refresh INTEGER NOT NULL DEFAULT 0,
			target_power TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS presets (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			icon TEXT NOT NULL DEFAULT 'sliders',
			description TEXT NOT NULL DEFAULT '',
			is_default INTEGER NOT NULL DEFAULT 0,
			is_builtin INTEGER NOT NULL DEFAULT 0,
			enabled INTEGER NOT NULL DEFAULT 0,
			hdr_enabled INTEGER NOT NULL DEFAULT 1,
			auto_hdr INTEGER NOT NULL DEFAULT 1,
			peak_nits INTEGER NOT NULL DEFAULT 1000,
			tone_mapping TEXT NOT NULL DEFAULT 'HGIG',
			color_temp_k INTEGER NOT NULL DEFAULT 6500,
			blue_light_filter INTEGER NOT NULL DEFAULT 0,
			resolution TEXT NOT NULL DEFAULT '',
			refresh_rate INTEGER NOT NULL DEFAULT 0,
			power_plan TEXT NOT NULL DEFAULT 'High Performance'
		);`,
		`CREATE TABLE IF NOT EXISTS game_automations (
			id TEXT PRIMARY KEY,
			game_id TEXT NOT NULL UNIQUE,
			preset_id TEXT NOT NULL,
			enabled INTEGER NOT NULL DEFAULT 1
		);`,
		`CREATE TABLE IF NOT EXISTS kv_settings (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL
		);`,
	}
	for _, q := range stmts {
		if _, err := s.db.Exec(q); err != nil {
			return fmt.Errorf("migrate failed: %w", err)
		}
	}
	return nil
}

func (s *Store) seedDefaults() error {
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM presets`).Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		builtins := []model.Preset{
			{
				ID:          "preset-cinematic-hdr",
				Name:        "电影级 HDR",
				Icon:        "sun",
				Description: "面向单机大作的高动态范围与画质均衡预设。",
				IsDefault:   true,
				IsBuiltin:   true,
				Enabled:     true,
				HDREnabled:  true,
				AutoHDR:     true,
				PeakNits:    1000,
				ToneMapping: "HGIG",
				ColorTempK:  6500,
				Resolution:  "3840x2160",
				RefreshRate: 144,
				PowerPlan:   "High Performance",
			},
			{
				ID:          "preset-esports",
				Name:        "电竞高刷",
				Icon:        "zap",
				Description: "优先最高刷新率与低延迟性能表现。",
				IsDefault:   false,
				IsBuiltin:   true,
				Enabled:     false,
				HDREnabled:  false,
				AutoHDR:     false,
				PeakNits:    600,
				ToneMapping: "DTM",
				ColorTempK:  6500,
				Resolution:  "1920x1080",
				RefreshRate: 240,
				PowerPlan:   "Ultimate Performance",
			},
			{
				ID:              "preset-night-warm",
				Name:            "夜间暖色 HDR",
				Icon:            "moon",
				Description:     "更低峰值亮度与暖色温，适合夜间长时间游玩。",
				IsDefault:       false,
				IsBuiltin:       true,
				Enabled:         false,
				HDREnabled:      true,
				AutoHDR:         true,
				PeakNits:        400,
				ToneMapping:     "Standard",
				ColorTempK:      5500,
				BlueLightFilter: true,
				Resolution:      "",
				RefreshRate:     120,
				PowerPlan:       "Balanced",
			},
			{
				ID:          "preset-sdr-classic",
				Name:        "经典 SDR / 怀旧",
				Icon:        "monitor",
				Description: "针对老游戏强制保持 SDR sRGB 色域与标准刷新率。",
				IsDefault:   false,
				IsBuiltin:   true,
				Enabled:     false,
				HDREnabled:  false,
				AutoHDR:     false,
				PeakNits:    300,
				ToneMapping: "Standard",
				ColorTempK:  6500,
				Resolution:  "",
				RefreshRate: 60,
				PowerPlan:   "Balanced",
			},
		}
		for _, p := range builtins {
			if err := s.UpsertPreset(p); err != nil {
				return err
			}
		}
	}

	// Migrate legacy English built-in preset names/descriptions to Chinese.
	legacyTranslations := []struct {
		id, oldName, newName, newDesc string
	}{
		{"preset-cinematic-hdr", "Cinematic HDR", "电影级 HDR", "面向单机大作的高动态范围与画质均衡预设。"},
		{"preset-esports", "Esports High-Refresh", "电竞高刷", "优先最高刷新率与低延迟性能表现。"},
		{"preset-night-warm", "Night / Warm HDR", "夜间暖色 HDR", "更低峰值亮度与暖色温，适合夜间长时间游玩。"},
		{"preset-sdr-classic", "SDR Classic / Retro", "经典 SDR / 怀旧", "针对老游戏强制保持 SDR sRGB 色域与标准刷新率。"},
	}
	for _, tr := range legacyTranslations {
		_, _ = s.db.Exec(
			`UPDATE presets SET name = ?, description = ? WHERE id = ? AND is_builtin = 1 AND name = ?`,
			tr.newName, tr.newDesc, tr.id, tr.oldName,
		)
	}

	// Clean up mistakenly scanned Xbox system folder entries (e.g. GameSave) with no executable.
	_, _ = s.db.Exec(`DELETE FROM games WHERE platform = 'Xbox' AND LOWER(title) IN ('gamesave', 'shaders', 'modifiablewindowsapps', 'wpsystem', 'windowsapps') AND executable = ''`)

	// Ensure default settings exist
	var raw string
	err := s.db.QueryRow(`SELECT value FROM kv_settings WHERE key = 'app_settings'`).Scan(&raw)
	if err == sql.ErrNoRows {
		return s.SaveSettings(DefaultSettings())
	}
	return err
}

// DefaultSettings returns clean initial settings aligned with the PRD/mockups.
func DefaultSettings() model.AppSettings {
	return model.AppSettings{
		GlobalAutoHDR:            true,
		RestoreStateOnExit:       true,
		AutoSwitchPowerPlan:      "Ultimate Performance",
		AutoRefreshRateMatching:  true,
		ProcessMonitoringHook:    true,
		ExitRestoreDelaySec:      4,
		StartWithWindows:         false,
		MinimizeToTrayOnClose:    true,
		CloseAction:              "ask",
		ShowDesktopNotifications: false,
		GlobalHotkeyHDR:          "Win + Alt + H",
		AppTheme:                 "浅色（毛玻璃）",
		DesktopBackdrop:          true,
		BackdropStyle:            "acrylic",
		ProxyMode:                "system",
		CustomProxyURL:           "",
		AutoCheckUpdates:         true,
		CustomGameDirectories:    []string{},
		PlatformAutoSync: map[string]bool{
			"steam": true,
			"epic":  true,
			"xbox":  true,
			"gog":   false,
		},
		DisplayTuning: model.DisplayTuning{
			PeakBrightnessNits:   1000,
			ColorSaturation:      55,
			BlackLevelLift:       10,
			ToneCurveSharpness:   45,
			SDRWhiteLevelApplied: false,
			HardwareNote:         "配置已保存在本地。Windows 公共 API 暂不开放任意显示器的 HDR 色调曲线、黑位或饱和度滑块，请使用 Windows HDR 校准工具生成 ICC 配置文件。",
		},
	}
}

// GetSettings loads app settings.
func (s *Store) GetSettings() (model.AppSettings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var raw string
	err := s.db.QueryRow(`SELECT value FROM kv_settings WHERE key = 'app_settings'`).Scan(&raw)
	if err == sql.ErrNoRows {
		return DefaultSettings(), nil
	}
	if err != nil {
		return model.AppSettings{}, err
	}
	out := DefaultSettings()
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return DefaultSettings(), err
	}
	if out.PlatformAutoSync == nil {
		out.PlatformAutoSync = DefaultSettings().PlatformAutoSync
	}
	if out.CustomGameDirectories == nil {
		out.CustomGameDirectories = []string{}
	}
	if out.AppTheme == "" || out.AppTheme == "Light (Glassmorphic)" {
		out.AppTheme = "浅色（毛玻璃）"
	}
	if out.BackdropStyle != "mica" && out.BackdropStyle != "acrylic" {
		out.BackdropStyle = "acrylic"
	}
	if out.ProxyMode != "system" && out.ProxyMode != "direct" && out.ProxyMode != "custom" {
		out.ProxyMode = "system"
	}
	if out.CloseAction != "ask" && out.CloseAction != "tray" && out.CloseAction != "exit" {
		out.CloseAction = "ask"
	}
	note := strings.TrimSpace(out.DisplayTuning.HardwareNote)
	if note == "" || strings.HasPrefix(note, "Values persist locally") || strings.HasPrefix(note, "Saved locally") {
		out.DisplayTuning.HardwareNote = DefaultSettings().DisplayTuning.HardwareNote
	}
	return out, nil
}

// SaveSettings persists app settings.
func (s *Store) SaveSettings(settings model.AppSettings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(
		`INSERT INTO kv_settings(key, value) VALUES('app_settings', ?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`,
		string(b),
	)
	return err
}

// SaveBaseline stores the active pre-game system baseline so crashes can still recover.
func (s *Store) SaveBaseline(b *model.SystemBaseline) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if b == nil {
		_, err := s.db.Exec(`DELETE FROM kv_settings WHERE key = 'active_baseline'`)
		return err
	}
	raw, err := json.Marshal(b)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(
		`INSERT INTO kv_settings(key, value) VALUES('active_baseline', ?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`,
		string(raw),
	)
	return err
}

// LoadBaseline returns a pending system baseline if one exists.
func (s *Store) LoadBaseline() (*model.SystemBaseline, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var raw string
	err := s.db.QueryRow(`SELECT value FROM kv_settings WHERE key = 'active_baseline'`).Scan(&raw)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var b model.SystemBaseline
	if err := json.Unmarshal([]byte(raw), &b); err != nil {
		return nil, err
	}
	return &b, nil
}

// ListGames returns all games sorted by last played then title.
func (s *Store) ListGames() ([]model.Game, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.Query(`
		SELECT id, title, executable, install_dir, launch_args, launch_uri,
		       platform, platform_app_id, cover_url, hero_url, is_favorite,
		       is_installed, hdr_support, playtime_hours, last_played_at,
		       process_name, preset_id, auto_hdr_enabled, target_refresh,
		       target_power, created_at
		FROM games
		ORDER BY COALESCE(last_played_at, '') DESC, LOWER(title) ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	games := make([]model.Game, 0)
	for rows.Next() {
		g, err := scanGame(rows)
		if err != nil {
			return nil, err
		}
		games = append(games, g)
	}
	return games, rows.Err()
}

// GetGame returns a single game by ID.
func (s *Store) GetGame(id string) (model.Game, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	row := s.db.QueryRow(`
		SELECT id, title, executable, install_dir, launch_args, launch_uri,
		       platform, platform_app_id, cover_url, hero_url, is_favorite,
		       is_installed, hdr_support, playtime_hours, last_played_at,
		       process_name, preset_id, auto_hdr_enabled, target_refresh,
		       target_power, created_at
		FROM games WHERE id = ?
	`, id)
	return scanGame(row)
}

type scanner interface {
	Scan(dest ...any) error
}

func scanGame(sc scanner) (model.Game, error) {
	var g model.Game
	var isFav, isInst int
	var lastPlayed sql.NullString
	var autoHDR sql.NullInt64
	var createdAt string

	err := sc.Scan(
		&g.ID, &g.Title, &g.Executable, &g.InstallDir, &g.LaunchArgs, &g.LaunchURI,
		&g.Platform, &g.PlatformAppID, &g.CoverURL, &g.HeroURL, &isFav,
		&isInst, &g.HDRSupport, &g.PlaytimeHours, &lastPlayed,
		&g.ProcessName, &g.PresetID, &autoHDR, &g.TargetRefresh,
		&g.TargetPower, &createdAt,
	)
	if err != nil {
		return model.Game{}, err
	}
	g.IsFavorite = isFav != 0
	g.IsInstalled = isInst != 0
	if lastPlayed.Valid && lastPlayed.String != "" {
		if t, err := time.Parse(time.RFC3339, lastPlayed.String); err == nil {
			g.LastPlayedAt = &t
		}
	}
	if autoHDR.Valid {
		v := autoHDR.Int64 != 0
		g.AutoHDREnabled = &v
	}
	if t, err := time.Parse(time.RFC3339, createdAt); err == nil {
		g.CreatedAt = t
	}
	return g, nil
}

// UpsertGame inserts or updates a game entry while preserving user fields when scanning.
func (s *Store) UpsertGame(g model.Game) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if g.CreatedAt.IsZero() {
		g.CreatedAt = time.Now().UTC()
	}
	var lastPlayed any
	if g.LastPlayedAt != nil {
		lastPlayed = g.LastPlayedAt.UTC().Format(time.RFC3339)
	}
	var autoHDR any
	if g.AutoHDREnabled != nil {
		autoHDR = boolToInt(*g.AutoHDREnabled)
	}
	_, err := s.db.Exec(`
		INSERT INTO games (
			id, title, executable, install_dir, launch_args, launch_uri,
			platform, platform_app_id, cover_url, hero_url, is_favorite,
			is_installed, hdr_support, playtime_hours, last_played_at,
			process_name, preset_id, auto_hdr_enabled, target_refresh,
			target_power, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			title = excluded.title,
			executable = excluded.executable,
			install_dir = excluded.install_dir,
			launch_args = excluded.launch_args,
			launch_uri = excluded.launch_uri,
			platform = excluded.platform,
			platform_app_id = excluded.platform_app_id,
			cover_url = CASE WHEN excluded.cover_url != '' THEN excluded.cover_url ELSE games.cover_url END,
			hero_url = CASE WHEN excluded.hero_url != '' THEN excluded.hero_url ELSE games.hero_url END,
			is_favorite = excluded.is_favorite,
			is_installed = excluded.is_installed,
			hdr_support = excluded.hdr_support,
			playtime_hours = excluded.playtime_hours,
			last_played_at = COALESCE(excluded.last_played_at, games.last_played_at),
			process_name = excluded.process_name,
			preset_id = excluded.preset_id,
			auto_hdr_enabled = excluded.auto_hdr_enabled,
			target_refresh = excluded.target_refresh,
			target_power = excluded.target_power
	`,
		g.ID, g.Title, g.Executable, g.InstallDir, g.LaunchArgs, g.LaunchURI,
		g.Platform, g.PlatformAppID, g.CoverURL, g.HeroURL, boolToInt(g.IsFavorite),
		boolToInt(g.IsInstalled), g.HDRSupport, g.PlaytimeHours, lastPlayed,
		g.ProcessName, g.PresetID, autoHDR, g.TargetRefresh,
		g.TargetPower, g.CreatedAt.UTC().Format(time.RFC3339),
	)
	return err
}

// MergeScannedGame inserts a new scanned game or updates only install metadata, preserving user customizations.
func (s *Store) MergeScannedGame(g model.Game) (added bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var existingID string
	err = s.db.QueryRow(`SELECT id FROM games WHERE id = ?`, g.ID).Scan(&existingID)
	if err == sql.ErrNoRows {
		if g.CreatedAt.IsZero() {
			g.CreatedAt = time.Now().UTC()
		}
		_, err = s.db.Exec(`
			INSERT INTO games (
				id, title, executable, install_dir, launch_args, launch_uri,
				platform, platform_app_id, cover_url, hero_url, is_favorite,
				is_installed, hdr_support, playtime_hours, process_name, created_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, ?, ?, ?, ?, ?)
		`,
			g.ID, g.Title, g.Executable, g.InstallDir, g.LaunchArgs, g.LaunchURI,
			g.Platform, g.PlatformAppID, g.CoverURL, g.HeroURL, boolToInt(g.IsInstalled),
			g.HDRSupport, g.PlaytimeHours, g.ProcessName, g.CreatedAt.UTC().Format(time.RFC3339),
		)
		return err == nil, err
	}
	if err != nil {
		return false, err
	}
	_, err = s.db.Exec(`
		UPDATE games SET
			title = ?,
			executable = CASE WHEN ? != '' THEN ? ELSE executable END,
			install_dir = ?,
			launch_args = CASE WHEN launch_args = '' AND ? != '' THEN ? ELSE launch_args END,
			launch_uri = CASE WHEN ? != '' THEN ? ELSE launch_uri END,
			cover_url = CASE WHEN cover_url = '' THEN ? ELSE cover_url END,
			hero_url = CASE WHEN hero_url = '' THEN ? ELSE hero_url END,
			is_installed = ?,
			process_name = CASE WHEN ? != '' THEN ? ELSE process_name END
		WHERE id = ?
	`,
		g.Title, g.Executable, g.Executable, g.InstallDir,
		g.LaunchArgs, g.LaunchArgs,
		g.LaunchURI, g.LaunchURI, g.CoverURL, g.HeroURL,
		boolToInt(g.IsInstalled), g.ProcessName, g.ProcessName, g.ID,
	)
	return false, err
}

// DeleteGame removes a game and its automation link.
func (s *Store) DeleteGame(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, _ = s.db.Exec(`DELETE FROM game_automations WHERE game_id = ?`, id)
	_, err := s.db.Exec(`DELETE FROM games WHERE id = ?`, id)
	return err
}

// ListPresets returns all presets.
func (s *Store) ListPresets() ([]model.Preset, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.Query(`
		SELECT id, name, icon, description, is_default, is_builtin, enabled,
		       hdr_enabled, auto_hdr, peak_nits, tone_mapping, color_temp_k,
		       blue_light_filter, resolution, refresh_rate, power_plan
		FROM presets ORDER BY is_default DESC, is_builtin DESC, LOWER(name) ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.Preset, 0)
	for rows.Next() {
		var p model.Preset
		var isDef, isBuilt, enabled, hdr, autoHDR, blue int
		if err := rows.Scan(
			&p.ID, &p.Name, &p.Icon, &p.Description, &isDef, &isBuilt, &enabled,
			&hdr, &autoHDR, &p.PeakNits, &p.ToneMapping, &p.ColorTempK,
			&blue, &p.Resolution, &p.RefreshRate, &p.PowerPlan,
		); err != nil {
			return nil, err
		}
		p.IsDefault = isDef != 0
		p.IsBuiltin = isBuilt != 0
		p.Enabled = enabled != 0
		p.HDREnabled = hdr != 0
		p.AutoHDR = autoHDR != 0
		p.BlueLightFilter = blue != 0
		out = append(out, p)
	}
	return out, rows.Err()
}

// UpsertPreset saves a preset.
func (s *Store) UpsertPreset(p model.Preset) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if strings.TrimSpace(p.ID) == "" {
		p.ID = fmt.Sprintf("preset-%d", time.Now().UnixNano())
	}
	if p.IsDefault {
		_, _ = s.db.Exec(`UPDATE presets SET is_default = 0`)
	}
	_, err := s.db.Exec(`
		INSERT INTO presets (
			id, name, icon, description, is_default, is_builtin, enabled,
			hdr_enabled, auto_hdr, peak_nits, tone_mapping, color_temp_k,
			blue_light_filter, resolution, refresh_rate, power_plan
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name = excluded.name,
			icon = excluded.icon,
			description = excluded.description,
			is_default = excluded.is_default,
			enabled = excluded.enabled,
			hdr_enabled = excluded.hdr_enabled,
			auto_hdr = excluded.auto_hdr,
			peak_nits = excluded.peak_nits,
			tone_mapping = excluded.tone_mapping,
			color_temp_k = excluded.color_temp_k,
			blue_light_filter = excluded.blue_light_filter,
			resolution = excluded.resolution,
			refresh_rate = excluded.refresh_rate,
			power_plan = excluded.power_plan
	`,
		p.ID, p.Name, p.Icon, p.Description, boolToInt(p.IsDefault), boolToInt(p.IsBuiltin),
		boolToInt(p.Enabled), boolToInt(p.HDREnabled), boolToInt(p.AutoHDR),
		p.PeakNits, p.ToneMapping, p.ColorTempK, boolToInt(p.BlueLightFilter),
		p.Resolution, p.RefreshRate, p.PowerPlan,
	)
	return err
}

// DeletePreset deletes a custom preset and unlinks any games using it.
func (s *Store) DeletePreset(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, _ = s.db.Exec(`DELETE FROM game_automations WHERE preset_id = ?`, id)
	_, _ = s.db.Exec(`UPDATE games SET preset_id = '' WHERE preset_id = ?`, id)
	_, err := s.db.Exec(`DELETE FROM presets WHERE id = ? AND is_builtin = 0`, id)
	return err
}

// ListGameAutomations returns all active game-to-preset automation links enriched with game & preset fields.
func (s *Store) ListGameAutomations() ([]model.GameAutomation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.Query(`
		SELECT a.id, a.game_id, g.title, g.platform, a.preset_id, p.name,
		       a.enabled, p.auto_hdr, p.hdr_enabled, p.refresh_rate, p.power_plan, p.peak_nits
		FROM game_automations a
		JOIN games g ON g.id = a.game_id
		JOIN presets p ON p.id = a.preset_id
		ORDER BY LOWER(g.title) ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.GameAutomation, 0)
	for rows.Next() {
		var item model.GameAutomation
		var en, autoHDR, hdr int
		if err := rows.Scan(
			&item.ID, &item.GameID, &item.GameTitle, &item.GamePlatform,
			&item.PresetID, &item.PresetName, &en, &autoHDR, &hdr,
			&item.RefreshRate, &item.PowerPlan, &item.PeakNits,
		); err != nil {
			return nil, err
		}
		item.Enabled = en != 0
		item.AutoHDR = autoHDR != 0
		item.HDREnabled = hdr != 0
		out = append(out, item)
	}
	return out, rows.Err()
}

// LinkGameToPreset creates or updates a game-to-preset link.
func (s *Store) LinkGameToPreset(gameID, presetID string, enabled bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := fmt.Sprintf("auto-%s", gameID)
	_, err := s.db.Exec(`
		INSERT INTO game_automations(id, game_id, preset_id, enabled)
		VALUES(?, ?, ?, ?)
		ON CONFLICT(game_id) DO UPDATE SET preset_id = excluded.preset_id, enabled = excluded.enabled
	`, id, gameID, presetID, boolToInt(enabled))
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`UPDATE games SET preset_id = ? WHERE id = ?`, presetID, gameID)
	return err
}

// ToggleGameAutomation enables or disables a game automation rule.
func (s *Store) ToggleGameAutomation(id string, enabled bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(`UPDATE game_automations SET enabled = ? WHERE id = ?`, boolToInt(enabled), id)
	return err
}

// DeleteGameAutomation removes a game automation link.
func (s *Store) DeleteGameAutomation(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var gameID string
	_ = s.db.QueryRow(`SELECT game_id FROM game_automations WHERE id = ?`, id).Scan(&gameID)
	if gameID != "" {
		_, _ = s.db.Exec(`UPDATE games SET preset_id = '' WHERE id = ?`, gameID)
	}
	_, err := s.db.Exec(`DELETE FROM game_automations WHERE id = ?`, id)
	return err
}

// RecordSessionUpdate updates last played timestamp and adds playtime hours.
func (s *Store) RecordSessionUpdate(gameID string, startedAt time.Time, addHours float64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(`
		UPDATE games
		SET last_played_at = ?, playtime_hours = playtime_hours + ?
		WHERE id = ?
	`, startedAt.UTC().Format(time.RFC3339), addHours, gameID)
	return err
}

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
