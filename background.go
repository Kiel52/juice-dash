package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

type snapshot struct {
	Games    []Game   `json:"games"`
	Sources  []string `json:"sources"`
	Warnings []string `json:"warnings"`
	Busy     bool     `json:"busy"`
	Revision int      `json:"revision"`
}

var view = snapshot{Games: []Game{}, Sources: []string{}, Warnings: []string{}}
var generation int
var picking atomic.Bool
var clients atomic.Int32

func cloneConfig() Config {
	next := Config{Folders: append([]string{}, cfg.Folders...), Manual: append([]string{}, cfg.Manual...), Overrides: map[string]string{}}
	for k, v := range cfg.Overrides {
		next.Overrides[k] = v
	}
	return next
}
func publish(games []Game, warnings []string, busy bool) {
	library = map[string]Game{}
	for i, g := range games {
		if path := cfg.Overrides[g.ID]; path != "" {
			g.Target = path
			g.File = path
			g.Store = "Personalizado"
			g.Root = ""
			games[i] = g
		}
		library[g.ID] = g
	}
	view = snapshot{games, append(append([]string{}, cfg.Folders...), cfg.Manual...), warnings, busy, view.Revision + 1}
}

// Caller holds mu. Never wait for disk traversal, PowerShell or a dialog
// under this lock. A new source invalidates all prior in-flight snapshots.
func refresh() {
	generation++
	id := generation
	c := cloneConfig()
	view.Sources = append(append([]string{}, c.Folders...), c.Manual...)
	view.Busy = true
	view.Revision++
	go func() {
		type batch struct {
			part     int
			games    []Game
			warnings []string
		}
		ch := make(chan batch, 4)
		go func() { games, w := collect(nil, c); ch <- batch{2, games, w} }()
		go func() {
			games, err := stores()
			var w []string
			if err != nil {
				w = []string{"Busca complementar do Windows indisponível."}
			}
			ch <- batch{1, games, w}
		}()
		go func() {
			games := manifests(steamRoot(), filepath.Join(os.Getenv("ProgramData"), "Epic", "EpicGamesLauncher", "Data", "Manifests"))
			ch <- batch{0, games, nil}
			ch <- batch{3, discover(commonFolders(), games), nil}
		}()
		var parts [4][]Game
		warnings := []string{}
		for count := 1; count <= 4; count++ {
			b := <-ch
			parts[b.part] = b.games
			warnings = append(warnings, b.warnings...)
			mu.Lock()
			if generation != id {
				mu.Unlock()
				return
			}
			merged := []Game{}
			for _, p := range parts {
				merged = append(merged, p...)
			}
			if count < 4 {
				for _, g := range view.Games {
					if g.Store != "Personalizado" {
						merged = append(merged, g)
					}
				}
			}
			all, _ := collect(merged, Config{})
			if count < 4 {
				found := map[string]bool{}
				for _, g := range all {
					found[g.ID] = true
				}
				for _, g := range view.Games {
					if g.Store == "Personalizado" && !found[g.ID] {
						all = append(all, g)
					}
				}
			}
			publish(all, append([]string{}, warnings...), count < 4)
			mu.Unlock()
		}
	}()
}
func state() snapshot { mu.Lock(); defer mu.Unlock(); return view }
func activeGames() []string {
	games := state().Games
	names := map[string]bool{}
	roots := map[string]string{}
	for _, g := range games {
		if g.Root != "" {
			roots[strings.ToLower(g.Root)+string(filepath.Separator)] = g.ID
		}
		if g.File != "" {
			names[strings.ToLower(filepath.Base(g.File))] = true
		}
	}
	paths := runningPaths(names, len(roots) > 0)
	ids := []string{}
	for _, g := range games {
		if paths[strings.ToLower(g.File)] {
			ids = append(ids, g.ID)
		}
	}
	for root, id := range roots {
		for path := range paths {
			if strings.HasPrefix(path, root) {
				ids = append(ids, id)
				break
			}
		}
	}
	return ids
}
func command(w http.ResponseWriter, r *http.Request, arg string) {
	output := json.NewEncoder(w)
	path := r.URL.Path
	switch path {
	case "/quit":
		output.Encode(true)
		go func() { time.Sleep(time.Second); os.Exit(0) }()
		return
	case "/state":
		latest := state()
		if arg == strconv.Itoa(latest.Revision) {
			output.Encode(nil)
		} else {
			output.Encode(latest)
		}
		return
	case "/active":
		output.Encode(activeGames())
		return
	case "/launch":
		mu.Lock()
		g, ok := library[arg]
		mu.Unlock()
		if !ok {
			http.Error(w, "Jogo indisponível. Atualize a biblioteca.", 400)
			return
		}
		if err := launch(g); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		overlayNotice(g.Name)
		output.Encode(true)
		return
	case "/scan":
		mu.Lock()
		if !view.Busy {
			refresh()
		}
		mu.Unlock()
		output.Encode(state())
		return
	case "/folder", "/manual", "/override", "/remove", "/restore", "/path":
	default:
		http.NotFound(w, r)
		return
	}
	var p string
	if path == "/path" {
		p = filepath.Clean(strings.Trim(strings.TrimSpace(arg), `"`))
		if !filepath.IsAbs(p) || strings.HasPrefix(p, `\\`) {
			http.Error(w, "Informe um caminho local completo.", 400)
			return
		}
		info, err := os.Stat(p)
		if err != nil {
			http.Error(w, "Caminho não encontrado.", 400)
			return
		}
		if info.IsDir() {
			path = "/folder"
		} else if executable(p) {
			path = "/manual"
		} else {
			http.Error(w, "Escolha uma pasta ou arquivo .exe.", 400)
			return
		}
	} else if path != "/remove" && path != "/restore" {
		if !picking.CompareAndSwap(false, true) {
			http.Error(w, "Já existe um seletor aberto.", 409)
			return
		}
		defer picking.Store(false)
		var e error
		p, e = pick(r.Context(), path == "/folder")
		if e != nil {
			http.Error(w, e.Error(), 500)
			return
		}
		if p == "" {
			output.Encode(nil)
			return
		}
		if path != "/folder" && !executable(p) {
			http.Error(w, "Selecione um arquivo .exe válido.", 400)
			return
		}
	}
	mu.Lock()
	defer mu.Unlock()
	next := cloneConfig()
	switch path {
	case "/remove":
		next.Folders = remove(next.Folders, arg)
		next.Manual = remove(next.Manual, arg)
	case "/manual":
		next.Manual = append(remove(next.Manual, p), p)
	case "/folder":
		next.Folders = append(remove(next.Folders, p), p)
	case "/override", "/restore":
		if _, ok := library[arg]; !ok {
			http.Error(w, "Jogo indisponível.", 400)
			return
		}
		if path == "/restore" {
			delete(next.Overrides, arg)
		} else {
			next.Overrides[arg] = p
		}
	}
	raw, _ := json.Marshal(next)
	if os.WriteFile(configPath+".tmp", raw, 0600) != nil || os.Rename(configPath+".tmp", configPath) != nil {
		http.Error(w, "Não foi possível salvar a biblioteca.", 500)
		return
	}
	cfg = next
	if path == "/manual" || path == "/override" {
		set := append([]Game{}, view.Games...)
		if path == "/manual" {
			set = append(set, localGame(p, "Manual"))
		}
		games, _ := collect(set, Config{})
		publish(games, []string{}, true)
	}
	refresh()
	output.Encode(view)
}
