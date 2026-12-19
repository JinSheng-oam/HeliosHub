package library

import "testing"

func TestParseSteamManifest(t *testing.T) {
	acf := `"AppState"
{
	"appid"		"1091500"
	"name"		"Cyberpunk 2077"
	"installdir"	"Cyberpunk 2077"
}`
	g, ok := ParseSteamManifest(acf, `D:\SteamLibrary\steamapps`)
	if !ok {
		t.Fatal("expected manifest to parse")
	}
	if g.ID != "steam-1091500" || g.Title != "Cyberpunk 2077" || g.Platform != "Steam" {
		t.Fatalf("unexpected game: %+v", g)
	}
	if g.LaunchURI != "steam://rungameid/1091500" {
		t.Fatalf("unexpected launch URI: %s", g.LaunchURI)
	}
}

func TestParseEpicManifest(t *testing.T) {
	raw := []byte(`{
		"DisplayName": "Alan Wake 2",
		"InstallLocation": "D:\\EpicGames\\AlanWake2",
		"LaunchExecutable": "AlanWake2.exe",
		"AppName": "aw2_app"
	}`)
	g, ok := ParseEpicManifest(raw)
	if !ok {
		t.Fatal("expected epic manifest to parse")
	}
	if g.ID != "epic-aw2_app" || g.Title != "Alan Wake 2" || g.Platform != "Epic" {
		t.Fatalf("unexpected game: %+v", g)
	}
	if g.ProcessName != "AlanWake2.exe" {
		t.Fatalf("unexpected process name: %s", g.ProcessName)
	}
}
