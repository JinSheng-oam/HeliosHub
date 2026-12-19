package watcher

import (
	"path/filepath"
	"testing"

	"github.com/JinSheng-oam/HeliosHub/internal/model"
	"github.com/JinSheng-oam/HeliosHub/internal/store"
)

func boolPtr(v bool) *bool { return &v }

func TestResolveEffectiveRulePerGameHDR(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	w := New(st, nil, nil, nil)

	// Case 1: Global Auto-HDR OFF, no per-game override, no preset => nil (stays OFF)
	enable, explicit, _, _ := w.resolveEffectiveRule(
		model.AppSettings{GlobalAutoHDR: false},
		model.Game{Title: "Normal Game", HDRSupport: "HDR"},
	)
	if enable != nil || explicit {
		t.Fatalf("expected nil/false, got %v/%v", enable, explicit)
	}

	// Case 2: Global Auto-HDR OFF, per-game switch ON => true, explicit=true
	enable, explicit, _, _ = w.resolveEffectiveRule(
		model.AppSettings{GlobalAutoHDR: false},
		model.Game{Title: "Cyberpunk", HDRSupport: "HDR", AutoHDREnabled: boolPtr(true)},
	)
	if enable == nil || !*enable || !explicit {
		t.Fatalf("expected true/true, got %v/%v", enable, explicit)
	}

	// Case 3: Global Auto-HDR ON, per-game switch OFF => false, explicit=true
	enable, explicit, _, _ = w.resolveEffectiveRule(
		model.AppSettings{GlobalAutoHDR: true},
		model.Game{Title: "CS2", HDRSupport: "Auto HDR", AutoHDREnabled: boolPtr(false)},
	)
	if enable == nil || *enable || !explicit {
		t.Fatalf("expected false/true, got %v/%v", enable, explicit)
	}
}

func TestSplitLaunchArgs(t *testing.T) {
	got := splitLaunchArgs(`-krqlv=hd --config "D:\My Games\cfg.ini" -SkipSplash`)
	want := []string{"-krqlv=hd", "--config", `D:\My Games\cfg.ini`, "-SkipSplash"}
	if len(got) != len(want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("arg[%d]: got %q, want %q", i, got[i], want[i])
		}
	}
}
