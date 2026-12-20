package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCollection(t *testing.T) {
	d := t.TempDir()
	for _, n := range []string{"setup.exe", "unins000.exe", "Game One/game.exe", "other.exe", "readme.txt", "redist/util.exe", "SteamGame.exe"} {
		p := filepath.Join(d, n)
		os.MkdirAll(filepath.Dir(p), 0700)
		if e := os.WriteFile(p, nil, 0600); e != nil {
			t.Fatal(e)
		}
	}
	games, w := collect([]Game{{Name: "SteamGame", Store: "Steam", Target: "steam://rungameid/123", File: filepath.Join(d, "SteamGame.exe")}}, Config{Folders: []string{d, d}, Manual: []string{filepath.Join(d, "other.exe")}})
	if len(games) != 3 || len(w) != 0 || games[2].Name != "Game One" || games[1].Store != "Manual" {
		t.Fatal(games, w)
	}
}
func TestLaunch(t *testing.T) {
	for _, status := range []int{403, 400} {
		r := httptest.NewRequest("POST", "http://"+host+"/launch", strings.NewReader("\"bad\""))
		r.Header.Set("Origin", "http://"+host)
		if status == 400 {
			r.Header.Set("X-JuiceDash", token)
		}
		w := httptest.NewRecorder()
		serve(w, r)
		if w.Code != status {
			t.Fatal(w.Code)
		}
	}
}
