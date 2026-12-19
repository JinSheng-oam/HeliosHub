package desktop

import "testing"

func TestParseHotkey(t *testing.T) {
	mods, vk, err := ParseHotkey("Win + Alt + H")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mods&(modWin|modAlt|modNoRepeat) != (modWin | modAlt | modNoRepeat) {
		t.Fatalf("unexpected mods: %#x", mods)
	}
	if vk != 'H' {
		t.Fatalf("expected vk 'H', got %#x", vk)
	}
}
