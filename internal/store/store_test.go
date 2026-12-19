package store

import (
	"path/filepath"
	"testing"

	"github.com/JinSheng-oam/HeliosHub/internal/model"
)

func TestStoreSeedAndCRUD(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	st, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer st.Close()

	presets, err := st.ListPresets()
	if err != nil {
		t.Fatalf("ListPresets failed: %v", err)
	}
	if len(presets) != 4 {
		t.Fatalf("expected 4 builtin presets, got %d", len(presets))
	}

	g := model.Game{
		ID:          "custom-test",
		Title:       "Aetherfall",
		Executable:  `C:\Games\Aetherfall.exe`,
		Platform:    "Custom",
		IsInstalled: true,
		HDRSupport:  "HDR",
	}
	if err := st.UpsertGame(g); err != nil {
		t.Fatalf("UpsertGame failed: %v", err)
	}
	if err := st.LinkGameToPreset(g.ID, presets[0].ID, true); err != nil {
		t.Fatalf("LinkGameToPreset failed: %v", err)
	}
	autos, err := st.ListGameAutomations()
	if err != nil {
		t.Fatalf("ListGameAutomations failed: %v", err)
	}
	if len(autos) != 1 || autos[0].GameTitle != "Aetherfall" {
		t.Fatalf("unexpected automations: %+v", autos)
	}
}
