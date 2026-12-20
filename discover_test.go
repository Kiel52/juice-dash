package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func put(t *testing.T, path, content string) {
	t.Helper()
	if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(path, []byte(content), 0600); e != nil {
		t.Fatal(e)
	}
}
func TestMultipleStores(t *testing.T) {
	root := t.TempDir()
	steam := filepath.Join(root, "Steam")
	other := filepath.Join(root, "Outra unidade")
	epic := filepath.Join(root, "Epic")
	put(t, filepath.Join(steam, "steamapps", "libraryfolders.vdf"), fmt.Sprintf(`"path" %q`, other))
	put(t, filepath.Join(other, "steamapps", "appmanifest_123.acf"), `"appid" "123" "name" "Jogo A" "StateFlags" "6" "installdir" "A"`)
	put(t, filepath.Join(other, "steamapps", "appmanifest_10.acf"), `"appid" "10" "name" "Jogo B" "StateFlags" "2"`)
	put(t, filepath.Join(other, "steamapps", "common", "A", "game.exe"), "")
	raw, _ := json.Marshal(map[string]string{"DisplayName": "Jogo C", "AppName": "C-123", "LaunchExecutable": "game.exe", "InstallLocation": root})
	put(t, filepath.Join(epic, "C.item"), "\ufeff"+string(raw))
	put(t, filepath.Join(epic, "bad.item"), "{")
	games := manifests(steam, epic)
	if len(games) != 2 || games[0].Steam != "123" || games[1].Store != "Epic Games" {
		t.Fatal(games)
	}
	if extra := discover([]string{filepath.Join(other, "steamapps", "common")}, games); len(extra) > 0 {
		t.Fatal(extra)
	}
}
func TestNestedAndHelpers(t *testing.T) {
	root := t.TempDir()
	for _, s := range []string{"Título/Binaries/Win64/MyGame-Win64-Shipping.exe", "Título/CrashReportClient.exe", "Extras/EasyAntiCheat.exe", "Título/unins000.exe", "Título/Redist/Install.exe", "Título/MyUpdater.exe", "Setup.exe"} {
		put(t, filepath.Join(root, s), "")
	}
	games := discover([]string{root}, nil)
	if len(games) != 1 || !strings.HasSuffix(games[0].File, "Shipping.exe") {
		t.Fatal(games)
	}
	manual, w := collect(nil, Config{Folders: []string{root}})
	if len(w) != 0 || len(manual) != 1 || manual[0].Name != "MyGame" {
		t.Fatal(manual, w)
	}
}
func TestOverride(t *testing.T) {
	oldCfg, oldView, oldLib := cfg, view, library
	defer func() { cfg = oldCfg; view = oldView; library = oldLib }()
	id := "id"
	cfg.Overrides = map[string]string{id: "new.exe"}
	publish([]Game{{Name: "Jogo", ID: id, Store: "Steam", Steam: "123", Target: "steam://rungameid/123"}}, nil, false)
	if library[id].Target != "new.exe" || library[id].Store != "Personalizado" || library[id].Steam != "123" {
		t.Fatal(library)
	}
}
func TestManualScanSpeed(t *testing.T) {
	root := t.TempDir()
	for n := 0; n < 120; n++ {
		dir := filepath.Join(root, fmt.Sprintf("Game %d", n))
		put(t, filepath.Join(dir, "game.exe"), "")
		for i := 0; i < 10; i++ {
			put(t, filepath.Join(dir, fmt.Sprintf("data%d.pak", i)), "")
		}
	}
	start := time.Now()
	games, _ := collect(nil, Config{Folders: []string{root}})
	t.Logf("120 pastas e 1.320 arquivos simulados: %v", time.Since(start))
	if len(games) != 120 {
		t.Fatal(len(games))
	}
}
