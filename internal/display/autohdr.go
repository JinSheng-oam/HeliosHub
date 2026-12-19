package display

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/sys/windows/registry"
)

const (
	gpuPrefsRegPath          = `Software\Microsoft\DirectX\UserGpuPreferences`
	globalSettingsValueName  = "DirectXUserGlobalSettings"
	defaultAppAutoHDROff     = 2096 // 0x830
	defaultAppAutoHDROn      = 2097 // 0x831 (bit 0 = 1)
)

// GetGlobalAutoHDR reads Windows 11's global Auto HDR flag from DirectXUserGlobalSettings.
func GetGlobalAutoHDR() (bool, error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, gpuPrefsRegPath, registry.QUERY_VALUE)
	if err != nil {
		if err == registry.ErrNotExist {
			return false, nil
		}
		return false, err
	}
	defer k.Close()

	raw, _, err := k.GetStringValue(globalSettingsValueName)
	if err != nil {
		if err == registry.ErrNotExist {
			return false, nil
		}
		return false, err
	}
	return parsePrefValue(raw, "AutoHDREnable") == "1", nil
}

// SetGlobalAutoHDR toggles Windows 11's global Auto HDR setting while preserving
// all other DirectXUserGlobalSettings flags (e.g. SwapEffectUpgradeEnable).
func SetGlobalAutoHDR(enable bool) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, gpuPrefsRegPath, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()

	raw, _, err := k.GetStringValue(globalSettingsValueName)
	if err != nil && err != registry.ErrNotExist {
		return err
	}
	val := "0"
	if enable {
		val = "1"
	}
	updated := setPrefKey(raw, "AutoHDREnable", val)
	return k.SetStringValue(globalSettingsValueName, updated)
}

// SetAppAutoHDR updates a specific executable's AutoHDREnable flag in UserGpuPreferences,
// preserving existing values (such as GpuPreference, AppStatus, and high flag bits).
func SetAppAutoHDR(exePath string, enable bool) error {
	exePath = strings.TrimSpace(exePath)
	if exePath == "" {
		return nil
	}
	exePath = filepath.Clean(exePath)

	k, _, err := registry.CreateKey(registry.CURRENT_USER, gpuPrefsRegPath, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()

	raw, _, err := k.GetStringValue(exePath)
	if err != nil && err != registry.ErrNotExist {
		return err
	}
	existing := parsePrefValue(raw, "AutoHDREnable")
	nextVal := computeAppAutoHDRValue(existing, enable)
	updated := setPrefKey(raw, "AutoHDREnable", nextVal)
	return k.SetStringValue(exePath, updated)
}

func computeAppAutoHDRValue(existing string, enable bool) string {
	existing = strings.TrimSpace(existing)
	if existing != "" {
		isHex := strings.HasPrefix(strings.ToLower(existing), "0x")
		var n uint64
		var err error
		if isHex {
			n, err = strconv.ParseUint(existing[2:], 16, 64)
		} else {
			n, err = strconv.ParseUint(existing, 10, 64)
		}
		if err == nil {
			if enable {
				n |= 1
			} else {
				n &^= 1
			}
			if isHex {
				return fmt.Sprintf("0x%x", n)
			}
			return strconv.FormatUint(n, 10)
		}
	}
	if enable {
		return strconv.Itoa(defaultAppAutoHDROn)
	}
	return strconv.Itoa(defaultAppAutoHDROff)
}

func parsePrefValue(raw, targetKey string) string {
	for _, part := range strings.Split(raw, ";") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		kv := strings.SplitN(part, "=", 2)
		if len(kv) == 2 && strings.EqualFold(strings.TrimSpace(kv[0]), targetKey) {
			return strings.TrimSpace(kv[1])
		}
	}
	return ""
}

func setPrefKey(raw, targetKey, targetVal string) string {
	parts := strings.Split(raw, ";")
	out := make([]string, 0, len(parts)+1)
	found := false
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		kv := strings.SplitN(part, "=", 2)
		if len(kv) == 2 && strings.EqualFold(strings.TrimSpace(kv[0]), targetKey) {
			out = append(out, targetKey+"="+targetVal)
			found = true
		} else {
			out = append(out, part)
		}
	}
	if !found {
		out = append(out, targetKey+"="+targetVal)
	}
	return strings.Join(out, ";") + ";"
}
