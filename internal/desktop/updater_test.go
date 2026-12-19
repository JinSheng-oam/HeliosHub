package desktop

import "testing"

func TestParseWindowsProxyServer(t *testing.T) {
	if got := ParseWindowsProxyServer("127.0.0.1:7897"); got != "http://127.0.0.1:7897" {
		t.Fatalf("got %q, want http://127.0.0.1:7897", got)
	}
	if got := ParseWindowsProxyServer("http=127.0.0.1:8080;https=127.0.0.1:7897"); got != "http://127.0.0.1:7897" {
		t.Fatalf("got %q, want http://127.0.0.1:7897", got)
	}
	if got := ParseWindowsProxyServer(""); got != "" {
		t.Fatalf("got %q, want empty", got)
	}
}

func TestCompareSemver(t *testing.T) {
	if CompareSemver("v1.3.0", "1.2.0") != 1 {
		t.Fatal("expected v1.3.0 > 1.2.0")
	}
	if CompareSemver("v1.10.0", "v1.2.9") != 1 {
		t.Fatal("expected v1.10.0 > v1.2.9")
	}
	if CompareSemver("v1.2.0", "1.2.0") != 0 {
		t.Fatal("expected v1.2.0 == 1.2.0")
	}
	if CompareSemver("1.1.9", "v1.2.0") != -1 {
		t.Fatal("expected 1.1.9 < v1.2.0")
	}
}

func TestPickBestWindowsAsset(t *testing.T) {
	assets := []githubAsset{
		{Name: "HeliosHub-v1.3.0-windows-amd64.zip", BrowserDownloadURL: "https://example.com/app.zip"},
		{Name: "HeliosHub.exe", BrowserDownloadURL: "https://example.com/HeliosHub.exe"},
	}
	got, ok := pickBestWindowsAsset(assets)
	if !ok || got.Name != "HeliosHub.exe" {
		t.Fatalf("got (%v, %v), want HeliosHub.exe", got.Name, ok)
	}
}

func TestResolveEffectiveProxy(t *testing.T) {
	if p, err := ResolveEffectiveProxy("direct", "http://127.0.0.1:7897"); err != nil || p != "" {
		t.Fatalf("direct failed: p=%q err=%v", p, err)
	}
	if p, err := ResolveEffectiveProxy("custom", "127.0.0.1:7897"); err != nil || p != "http://127.0.0.1:7897" {
		t.Fatalf("custom failed: p=%q err=%v", p, err)
	}
	if _, err := ResolveEffectiveProxy("custom", ""); err == nil {
		t.Fatal("expected error for empty custom proxy")
	}
}
