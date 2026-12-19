package library

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/JinSheng-oam/HeliosHub/internal/model"
	"golang.org/x/sys/windows/registry"
)

type acgSignature struct {
	idPrefix    string
	title       string
	platform    string
	exeRelPaths []string
	processName string
	defaultArgs string
	hdrSupport  string
}

var knownACGTitles = []acgSignature{
	{
		idPrefix: "hoyo-genshin",
		title:    "原神",
		platform: "HoYoPlay",
		exeRelPaths: []string{
			"YuanShen.exe",
			"GenshinImpact.exe",
			filepath.Join("Genshin Impact game", "YuanShen.exe"),
			filepath.Join("Genshin Impact game", "GenshinImpact.exe"),
		},
		hdrSupport: "Auto HDR",
	},
	{
		idPrefix: "hoyo-starrail",
		title:    "崩坏：星穹铁道",
		platform: "HoYoPlay",
		exeRelPaths: []string{
			"StarRail.exe",
			filepath.Join("Star Rail Game", "StarRail.exe"),
		},
		hdrSupport: "Auto HDR",
	},
	{
		idPrefix: "hoyo-zzz",
		title:    "绝区零",
		platform: "HoYoPlay",
		exeRelPaths: []string{
			"ZenlessZoneZero.exe",
			filepath.Join("ZenlessZoneZero Game", "ZenlessZoneZero.exe"),
		},
		hdrSupport: "Auto HDR",
	},
	{
		idPrefix: "hoyo-bh3",
		title:    "崩坏3",
		platform: "HoYoPlay",
		exeRelPaths: []string{
			"BH3.exe",
			filepath.Join("Games", "BH3.exe"),
		},
		hdrSupport: "Auto HDR",
	},
	{
		idPrefix: "kuro-wuwa",
		title:    "鸣潮",
		platform: "Kuro",
		exeRelPaths: []string{
			filepath.Join("Wuthering Waves Game", "Client", "Binaries", "Win64", "Client-Win64-Shipping.exe"),
			filepath.Join("Client", "Binaries", "Win64", "Client-Win64-Shipping.exe"),
			filepath.Join("Wuthering Waves Game", "Wuthering Waves.exe"),
			"Wuthering Waves.exe",
		},
		processName: "Client-Win64-Shipping.exe",
		defaultArgs: "-krqlv=hd",
		hdrSupport:  "HDR",
	},
}

// ScanHoYoPlay discovers installed HoYoverse games (Genshin, Star Rail, ZZZ, Honkai Impact 3rd)
// via the HYP launcher registry keys and Windows Uninstall registry entries.
func ScanHoYoPlay() []model.Game {
	roots := collectHoYoRoots()
	return matchACGRoots(roots, "HoYoPlay")
}

// ScanKuroGames discovers Wuthering Waves (鸣潮) via Windows Uninstall registry keys
// and common install directories, automatically applying `-krqlv=hd` so direct launch works.
func ScanKuroGames() []model.Game {
	roots := collectKuroRoots()
	return matchACGRoots(roots, "Kuro")
}

func matchACGRoots(roots []string, platformFilter string) []model.Game {
	var hoyoArt map[string]string
	if platformFilter == "HoYoPlay" {
		hoyoArt = fetchHoYoArtworkMap()
	}

	out := make([]model.Game, 0)
	seen := make(map[string]struct{})
	for _, root := range roots {
		cleanRoot := filepath.Clean(strings.Trim(strings.TrimSpace(root), `"`))
		if !dirExists(cleanRoot) {
			continue
		}
		for _, sig := range knownACGTitles {
			if sig.platform != platformFilter {
				continue
			}
			for _, rel := range sig.exeRelPaths {
				exe := filepath.Join(cleanRoot, rel)
				if !fileExists(exe) {
					continue
				}
				id := sig.idPrefix
				if _, dup := seen[id]; dup {
					break
				}
				seen[id] = struct{}{}
				installDir := filepath.Dir(exe)
				proc := sig.processName
				if proc == "" {
					proc = filepath.Base(exe)
				}
				cover := findLocalDirCover(installDir)
				if cover == "" {
					cover = findLocalDirCover(cleanRoot)
				}
				hero := cover
				if cover == "" {
					if sig.platform == "HoYoPlay" {
						if bg := hoyoArt[id]; bg != "" {
							cover = bg
							hero = bg
						}
					} else if id == "kuro-wuwa" {
						const wuwaHero = "https://cdn.akamai.steamstatic.com/steam/apps/3513350/library_hero.jpg"
						cover = wuwaHero
						hero = wuwaHero
					}
				}
				out = append(out, model.Game{
					ID:          id,
					Title:       sig.title,
					Executable:  exe,
					InstallDir:  installDir,
					LaunchArgs:  sig.defaultArgs,
					Platform:    sig.platform,
					CoverURL:    cover,
					HeroURL:     hero,
					IsInstalled: true,
					HDRSupport:  sig.hdrSupport,
					ProcessName: proc,
				})
				break
			}
		}
	}
	return out
}

func fetchHoYoArtworkMap() map[string]string {
	out := make(map[string]string)
	client := &http.Client{Timeout: 6 * time.Second}
	resp, err := client.Get("https://hyp-api.mihoyo.com/hyp/hyp-connect/api/getGames?launcher_id=jGHBHlcOq1&language=zh-cn")
	if err != nil {
		return out
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return out
	}
	var payload struct {
		Data struct {
			Games []struct {
				Biz     string `json:"biz"`
				Display struct {
					Background struct {
						URL string `json:"url"`
					} `json:"background"`
				} `json:"display"`
			} `json:"games"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return out
	}
	bizToID := map[string]string{
		"hk4e_cn":  "hoyo-genshin",
		"hkrpg_cn": "hoyo-starrail",
		"nap_cn":   "hoyo-zzz",
		"bh3_cn":   "hoyo-bh3",
	}
	for _, g := range payload.Data.Games {
		if id, ok := bizToID[g.Biz]; ok && g.Display.Background.URL != "" {
			out[id] = g.Display.Background.URL
		}
	}
	return out
}

func collectHoYoRoots() []string {
	var roots []string
	// 1. Check HKCU\Software\miHoYo\HYP\*
	for _, base := range []string{`Software\miHoYo\HYP`, `Software\Cognosphere\HYP`} {
		k, err := registry.OpenKey(registry.CURRENT_USER, base, registry.ENUMERATE_SUB_KEYS|registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		if p, _, err := k.GetStringValue("InstallPath"); err == nil && p != "" {
			roots = append(roots, p)
		}
		subkeys, _ := k.ReadSubKeyNames(-1)
		for _, sk := range subkeys {
			skKey, err := registry.OpenKey(k, sk, registry.ENUMERATE_SUB_KEYS|registry.QUERY_VALUE)
			if err != nil {
				continue
			}
			// Nested game IDs under HYP\1_0\<game_biz>
			inner, _ := skKey.ReadSubKeyNames(-1)
			for _, ik := range inner {
				gk, err := registry.OpenKey(skKey, ik, registry.QUERY_VALUE)
				if err != nil {
					continue
				}
				for _, valName := range []string{"GameInstallPath", "InstallPath"} {
					if v, _, err := gk.GetStringValue(valName); err == nil && v != "" {
						roots = append(roots, v)
					}
				}
				_ = gk.Close()
			}
			_ = skKey.Close()
		}
		_ = k.Close()
	}

	// 2. Check Uninstall registry keys
	uninstallPaths := collectUninstallPaths([]string{
		"genshin", "yuanshen", "原神",
		"star rail", "starrail", "星穹铁道",
		"zenless", "绝区零",
		"honkai", "崩坏", "bh3", "hoyoplay", "mihoyo",
	})
	roots = append(roots, uninstallPaths...)

	// 3. Common folder names across all mounted drives
	for _, drive := range listWindowsDrives() {
		for _, sub := range []string{
			`HoYoPlay\games`,
			`miHoYo Launcher\games`,
			`Genshin Impact`,
			`Star Rail`,
			`ZenlessZoneZero`,
			`原神`,
			`崩坏：星穹铁道`,
			`绝区零`,
			`Game\HoYoPlay\games`,
			`Games\HoYoPlay\games`,
		} {
			p := filepath.Join(drive, sub)
			if dirExists(p) {
				roots = append(roots, p)
				// Also include immediate child folders under ...\games
				if strings.HasSuffix(strings.ToLower(sub), "games") {
					if entries, err := os.ReadDir(p); err == nil {
						for _, e := range entries {
							if e.IsDir() {
								roots = append(roots, filepath.Join(p, e.Name()))
							}
						}
					}
				}
			}
		}
	}
	return roots
}

func collectKuroRoots() []string {
	var roots []string
	roots = append(roots, collectUninstallPaths([]string{
		"wuthering", "鸣潮", "krlauncher", "kuro",
	})...)

	for _, drive := range listWindowsDrives() {
		for _, sub := range []string{
			`Wuthering Waves`,
			`鸣潮`,
			`Game\Wuthering Waves`,
			`Games\Wuthering Waves`,
			`Game\鸣潮`,
			`Games\鸣潮`,
		} {
			p := filepath.Join(drive, sub)
			if dirExists(p) {
				roots = append(roots, p)
			}
		}
	}
	return roots
}

func collectUninstallPaths(keywords []string) []string {
	var paths []string
	regRoots := []struct {
		root registry.Key
		path string
	}{
		{registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`},
		{registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall`},
		{registry.CURRENT_USER, `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`},
	}

	for _, rr := range regRoots {
		k, err := registry.OpenKey(rr.root, rr.path, registry.ENUMERATE_SUB_KEYS)
		if err != nil {
			continue
		}
		subkeys, err := k.ReadSubKeyNames(-1)
		if err != nil {
			_ = k.Close()
			continue
		}
		for _, sk := range subkeys {
			gk, err := registry.OpenKey(k, sk, registry.QUERY_VALUE)
			if err != nil {
				continue
			}
			displayName, _, _ := gk.GetStringValue("DisplayName")
			installLoc, _, _ := gk.GetStringValue("InstallLocation")
			uninstallStr, _, _ := gk.GetStringValue("UninstallString")
			_ = gk.Close()

			nameLower := strings.ToLower(displayName + " " + sk)
			matched := false
			for _, kw := range keywords {
				if strings.Contains(nameLower, kw) {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
			if strings.TrimSpace(installLoc) != "" {
				paths = append(paths, installLoc)
			}
			if strings.TrimSpace(uninstallStr) != "" {
				trimmed := strings.Trim(strings.TrimSpace(uninstallStr), `"`)
				if idx := strings.Index(strings.ToLower(trimmed), ".exe"); idx > 0 {
					paths = append(paths, filepath.Dir(trimmed[:idx+4]))
				}
			}
		}
		_ = k.Close()
	}
	return paths
}

// MatchACGSigByExecutable checks if a manually added executable matches a known ACG game
// (e.g. Wuthering Waves) and returns recommended defaults (launchArgs, processName, title).
func MatchACGSigByExecutable(exePath string) (title, launchArgs, processName, hdrSupport string, ok bool) {
	lower := strings.ToLower(exePath)
	switch {
	case strings.Contains(lower, "client-win64-shipping.exe") && strings.Contains(lower, "wuthering"):
		return "鸣潮", "-krqlv=hd", "Client-Win64-Shipping.exe", "HDR", true
	case strings.Contains(lower, "wuthering waves.exe"):
		return "鸣潮", "-krqlv=hd", "Client-Win64-Shipping.exe", "HDR", true
	case strings.HasSuffix(lower, `\yuanshen.exe`) || strings.HasSuffix(lower, `\genshinimpact.exe`):
		return "原神", "", filepath.Base(exePath), "Auto HDR", true
	case strings.HasSuffix(lower, `\starrail.exe`):
		return "崩坏：星穹铁道", "", "StarRail.exe", "Auto HDR", true
	case strings.HasSuffix(lower, `\zenlesszonezero.exe`):
		return "绝区零", "", "ZenlessZoneZero.exe", "Auto HDR", true
	default:
		return "", "", "", "", false
	}
}
