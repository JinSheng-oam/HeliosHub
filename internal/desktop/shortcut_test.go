package desktop

import "testing"

func TestSanitizeShortcutName(t *testing.T) {
	got := SanitizeShortcutName(`黑神话: 悟空 / "豪华版"`)
	want := `黑神话_ 悟空 _ _豪华版_`
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if SanitizeShortcutName("   ") != "Game" {
		t.Fatal("expected fallback Game")
	}
}
