package power

import (
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"syscall"

	"github.com/JinSheng-oam/HeliosHub/internal/model"
)

// Manager abstracts Windows power scheme operations.
type Manager interface {
	ListPlans() ([]model.PowerPlan, error)
	GetActivePlan() (model.PowerPlan, error)
	SetActivePlan(guid string) error
	SetPlanByName(name string) (string, error)
}

// WindowsManager manages Windows power plans via powercfg.
type WindowsManager struct{}

// NewManager creates a Windows power plan manager.
func NewManager() Manager {
	return &WindowsManager{}
}

var planLineRe = regexp.MustCompile(`([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12})\s+\(([^)]+)\)\s*(\*)?`)

// ListPlans lists all Windows power plans available on the system.
func (w *WindowsManager) ListPlans() ([]model.PowerPlan, error) {
	out, err := runPowercfg("/list")
	if err != nil {
		return nil, err
	}
	return ParsePowercfgList(out), nil
}

// ParsePowercfgList parses output of `powercfg /list`.
func ParsePowercfgList(output string) []model.PowerPlan {
	var plans []model.PowerPlan
	for _, line := range strings.Split(output, "\n") {
		matches := planLineRe.FindStringSubmatch(line)
		if len(matches) >= 3 {
			plans = append(plans, model.PowerPlan{
				GUID:   strings.ToLower(matches[1]),
				Name:   strings.TrimSpace(matches[2]),
				Active: len(matches) >= 4 && strings.TrimSpace(matches[3]) == "*",
			})
		}
	}
	return plans
}

// GetActivePlan returns the currently active Windows power plan.
func (w *WindowsManager) GetActivePlan() (model.PowerPlan, error) {
	plans, err := w.ListPlans()
	if err != nil {
		return model.PowerPlan{}, err
	}
	for _, p := range plans {
		if p.Active {
			return p, nil
		}
	}
	if len(plans) > 0 {
		return plans[0], nil
	}
	return model.PowerPlan{}, fmt.Errorf("no Windows power plans found")
}

// SetActivePlan activates the power plan matching the given GUID.
func (w *WindowsManager) SetActivePlan(guid string) error {
	guid = strings.TrimSpace(guid)
	if guid == "" {
		return fmt.Errorf("empty power plan GUID")
	}
	_, err := runPowercfg("/setactive", guid)
	return err
}

// SetPlanByName matches a power plan name loosely (e.g. "High Performance", "Ultimate Performance", "Balanced") and activates it.
func (w *WindowsManager) SetPlanByName(name string) (string, error) {
	plans, err := w.ListPlans()
	if err != nil {
		return "", err
	}
	target := strings.ToLower(strings.TrimSpace(name))
	if target == "" || target == "none" || target == "keep current" {
		return "", nil
	}

	// Exact match first, then substring match, then localized Chinese equivalents.
	aliases := powerPlanAliases(target)
	for _, p := range plans {
		lower := strings.ToLower(p.Name)
		if lower == target {
			return p.GUID, w.SetActivePlan(p.GUID)
		}
	}
	for _, p := range plans {
		lower := strings.ToLower(p.Name)
		for _, a := range aliases {
			if strings.Contains(lower, a) {
				return p.GUID, w.SetActivePlan(p.GUID)
			}
		}
	}
	// Fallback well-known GUIDs for standard Windows plans.
	wellKnown := map[string]string{
		"balanced":             "381b4222-f694-41f0-9685-ff5bb260df2e",
		"high performance":     "8c5e7fda-e8bf-4a96-9a85-a6e23a8c635c",
		"power saver":          "a1841308-3541-4fab-bc81-f71556f20b4a",
		"ultimate performance": "e9a42b02-d5df-448d-aa00-03f14749eb61",
	}
	for key, guid := range wellKnown {
		if strings.Contains(target, key) {
			if err := w.SetActivePlan(guid); err == nil {
				return guid, nil
			}
		}
	}
	return "", fmt.Errorf("power plan %q not found on this system", name)
}

func powerPlanAliases(target string) []string {
	switch {
	case strings.Contains(target, "ultimate") || strings.Contains(target, "卓越"):
		return []string{"ultimate", "卓越", "high performance", "高性能"}
	case strings.Contains(target, "high") || strings.Contains(target, "高"):
		return []string{"high performance", "高性能", "ultimate", "卓越"}
	case strings.Contains(target, "saver") || strings.Contains(target, "节能"):
		return []string{"power saver", "节能"}
	case strings.Contains(target, "balanced") || strings.Contains(target, "standard") || strings.Contains(target, "平衡"):
		return []string{"balanced", "平衡", "standard"}
	default:
		return []string{target}
	}
}

func runPowercfg(args ...string) (string, error) {
	cmd := exec.Command("powercfg", args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("powercfg %s failed: %w (%s)", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return string(out), nil
}
