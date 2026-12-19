package display

import "testing"

func TestSetPrefKey(t *testing.T) {
	got := setPrefKey("SwapEffectUpgradeEnable=1;AutoHDREnable=0;", "AutoHDREnable", "1")
	want := "SwapEffectUpgradeEnable=1;AutoHDREnable=1;"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	got = setPrefKey("GpuPreference=2;", "AutoHDREnable", "2097")
	want = "GpuPreference=2;AutoHDREnable=2097;"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestComputeAppAutoHDRValue(t *testing.T) {
	if got := computeAppAutoHDRValue("", true); got != "2097" {
		t.Fatalf("empty on: got %q, want 2097", got)
	}
	if got := computeAppAutoHDRValue("", false); got != "2096" {
		t.Fatalf("empty off: got %q, want 2096", got)
	}
	if got := computeAppAutoHDRValue("0x1830", true); got != "0x1831" {
		t.Fatalf("hex on: got %q, want 0x1831", got)
	}
	if got := computeAppAutoHDRValue("2097", false); got != "2096" {
		t.Fatalf("dec off: got %q, want 2096", got)
	}
}
