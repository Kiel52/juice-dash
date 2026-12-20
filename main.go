package main

import (
	"crypto/rand"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

//go:embed index.html
var html []byte

//go:embed logo.png
var logo []byte

type Game struct{ Name, Store, Target, Steam, File, ID string }
type Config struct{ Folders, Manual []string }

var cfg Config
var configPath string
var library = map[string]Game{}
var mu sync.Mutex
var lastSeen atomic.Int64
var skip = regexp.MustCompile("(?i)^(unins|install|setup|redist|vcredist|vc_redist|dxsetup|crash|report|easyanticheat|battleye|unitycrash|dotnet|updat|repair|helper|ue4prereq|notification|cef|webview|benchmark|config|support|directx|maintenancetool)|helper[.]exe$")

func executable(p string) bool {
	info, e := os.Stat(p)
	return filepath.IsAbs(p) && strings.EqualFold(filepath.Ext(p), ".exe") && e == nil && info.Mode().IsRegular()
}
func localGame(p, store string) Game {
	name := strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))
	if strings.EqualFold(name, "game") || strings.EqualFold(name, "start") || strings.EqualFold(name, "launcher") {
		name = filepath.Base(filepath.Dir(p))
	}
	return Game{Name: strings.ReplaceAll(name, "_", " "), Target: p, File: p, Store: store}
}
func collect(initial []Game, c Config) ([]Game, []string) {
	result := []Game{}
	warnings := []string{}
	seen := map[string]bool{}
	add := func(g Game) {
		key := strings.ToLower(filepath.Clean(g.Target))
		if seen[key] || g.Name == "" {
			return
		}
		seen[key] = true
		if g.File != "" {
			seen[strings.ToLower(filepath.Clean(g.File))] = true
		}
		g.ID = fmt.Sprintf("%x", sha256.Sum256([]byte(key)))[:24]
		result = append(result, g)
	}
	for _, g := range initial {
		add(g)
	}
	for _, p := range c.Manual {
		if executable(p) {
			add(localGame(p, "Manual"))
		} else {
			warnings = append(warnings, "Arquivo indisponível: "+p)
		}
	}
	for _, folder := range c.Folders {
		missed := false
		filepath.WalkDir(folder, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				missed = true
				return nil
			}
			if d.Type()&fs.ModeSymlink != 0 {
				return nil
			}
			if d.IsDir() {
				switch strings.ToLower(d.Name()) {
				case "windows", "$recycle.bin", "system volume information", "_commonredist", "redist", "directx", "__installer", "prereqs":
					return fs.SkipDir
				}
			} else if strings.EqualFold(filepath.Ext(p), ".exe") && !skip.MatchString(d.Name()) && d.Type().IsRegular() {
				add(localGame(p, "Pasta"))
			}
			return nil
		})
		if missed {
			warnings = append(warnings, "Leitura incompleta: "+folder)
		}
	}
	return result, warnings
}

var digits = regexp.MustCompile("^[0-9]+$")
var client = http.Client{Timeout: 9 * time.Second}
var throttle = time.Tick(400 * time.Millisecond)

func lookup(term string) []map[string]string {
	out := []map[string]string{}
	if digits.MatchString(term) {
		return append(out, map[string]string{"id": term, "name": "Steam " + term})
	}
	<-throttle
	r, e := client.Get("https://store.steampowered.com/api/storesearch/?l=english&cc=br&term=" + url.QueryEscape(term))
	if e != nil {
		return out
	}
	defer r.Body.Close()
	var data struct {
		Items []struct {
			ID   int
			Name string
		}
	}
	if json.NewDecoder(io.LimitReader(r.Body, 2<<20)).Decode(&data) == nil {
		for _, item := range data.Items {
			if item.ID > 0 {
				out = append(out, map[string]string{"id": fmt.Sprint(item.ID), "name": item.Name})
			}
		}
	}
	return out
}

const host = "127.0.0.1:8477"

var token = fmt.Sprintf("%x", randBytes())

func randBytes() []byte {
	b := make([]byte, 24)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return b
}
func serve(w http.ResponseWriter, r *http.Request) {
	if r.Host != host {
		http.Error(w, "Host", 403)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Referrer-Policy", "no-referrer")
	if r.Method == "GET" {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(html)
		case "/logo.png":
			w.Header().Set("Content-Type", "image/png")
			w.Write(logo)
		case "/token":
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(token)
		default:
			http.NotFound(w, r)
		}
		return
	}
	if r.Method != "POST" || r.Header.Get("Origin") != "http://"+host || r.Header.Get("X-JuiceDash") != token {
		http.Error(w, "Acesso negado", 403)
		return
	}
	var arg string
	if json.NewDecoder(io.LimitReader(r.Body, 8192)).Decode(&arg) != nil {
		http.Error(w, "Pedido inválido", 400)
		return
	}
	lastSeen.Store(time.Now().Unix())
	output := json.NewEncoder(w)
	if r.URL.Path == "/alive" {
		output.Encode(true)
		return
	}
	if r.URL.Path == "/assets" {
		output.Encode(assets(arg))
		return
	}
	if r.URL.Path == "/search" {
		output.Encode(lookup(arg))
		return
	}
	mu.Lock()
	defer mu.Unlock()
	defer func() { lastSeen.Store(time.Now().Unix()) }()
	next := Config{Folders: append([]string{}, cfg.Folders...), Manual: append([]string{}, cfg.Manual...)}
	switch r.URL.Path {
	case "/quit":
		output.Encode(true)
		go func() { time.Sleep(time.Second); os.Exit(0) }()
		return
	case "/launch":
		g, ok := library[arg]
		if !ok || launch(g) != nil {
			http.Error(w, "Confira se o jogo e o launcher continuam instalados.", 400)
			return
		}
		output.Encode(true)
		return
	case "/folder", "/manual":
		folder := r.URL.Path == "/folder"
		p, e := pick(folder)
		if e != nil {
			http.Error(w, "Não foi possível abrir o seletor do Windows.", 500)
			return
		}
		if p == "" {
			output.Encode(nil)
			return
		}
		list := &next.Folders
		if !folder {
			if !executable(p) {
				http.Error(w, "Selecione um executável válido.", 400)
				return
			}
			list = &next.Manual
		}
		*list = append(remove(*list, p), p)
	case "/remove":
		next.Folders = remove(next.Folders, arg)
		next.Manual = remove(next.Manual, arg)
	case "/scan":
	default:
		http.NotFound(w, r)
		return
	}
	if r.URL.Path != "/scan" {
		data, _ := json.Marshal(next)
		if os.WriteFile(configPath+".tmp", data, 0600) != nil || os.Rename(configPath+".tmp", configPath) != nil {
			http.Error(w, "Não consegui salvar as fontes.", 500)
			return
		}
		cfg = next
	}
	initial, e := stores()
	games, warnings := collect(initial, cfg)
	if e != nil {
		warnings = append(warnings, "Não foi possível consultar as lojas pelo Windows PowerShell.")
	}
	library = map[string]Game{}
	for _, g := range games {
		library[g.ID] = g
	}
	output.Encode(map[string]any{"games": games, "sources": append(next.Folders, next.Manual...), "warnings": warnings})
}
func remove(list []string, p string) []string {
	out := []string{}
	for _, s := range list {
		if !strings.EqualFold(s, p) {
			out = append(out, s)
		}
	}
	return out
}
func main() {
	dir, _ := os.UserConfigDir()
	dir = filepath.Join(dir, "JuiceDash")
	os.MkdirAll(dir, 0700)
	configPath = filepath.Join(dir, "sources.json")
	data, _ := os.ReadFile(configPath)
	json.Unmarshal(data, &cfg)
	l, e := net.Listen("tcp", host)
	if e != nil {
		window("http://" + host)
		return
	}
	lastSeen.Store(time.Now().Unix())
	go func() {
		for range time.Tick(30 * time.Second) {
			if time.Now().Unix()-lastSeen.Load() > 180 && mu.TryLock() {
				if time.Now().Unix()-lastSeen.Load() > 180 {
					os.Exit(0)
				}
				mu.Unlock()
			}
		}
	}()
	go window("http://" + host)
	server := http.Server{Handler: http.HandlerFunc(serve), ReadHeaderTimeout: 5 * time.Second}
	server.Serve(l)
}
