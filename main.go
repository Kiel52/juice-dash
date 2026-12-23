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

//go:embed dash.css
var css []byte

//go:embed logo.png
var logo []byte

type Game struct{ Name, Store, Target, Steam, File, ID, Root string }
type Config struct {
	Folders, Manual []string
	Overrides       map[string]string
}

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
	return Game{Name: strings.ReplaceAll(cleanName.ReplaceAllString(name, ""), "_", " "), Target: p, File: p, Store: store}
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
		if g.ID == "" {
			g.ID = fmt.Sprintf("%x", sha256.Sum256([]byte(key)))[:24]
		}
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
				if p != folder && blocked.MatchString(d.Name()) {
					return fs.SkipDir
				}
			} else if candidate(d.Name()) && d.Type().IsRegular() {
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
		case "/dash.css":
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			w.Write(css)
		case "/logo.png":
			w.Header().Set("Content-Type", "image/png")
			w.Write(logo)
		case "/session":
			if r.Header.Get("Accept") != "text/event-stream" || r.Header.Get("Sec-Fetch-Site") != "same-origin" {
				http.Error(w, "Evento inválido", 400)
				return
			}
			w.Header().Set("Content-Type", "text/event-stream")
			clients.Add(1)
			defer clients.Add(-1)
			ticker := time.NewTicker(20 * time.Second)
			defer ticker.Stop()
			for {
				lastSeen.Store(time.Now().Unix())
				if _, e := fmt.Fprint(w, ": juice\n\n"); e != nil {
					return
				}
				w.(http.Flusher).Flush()
				select {
				case <-r.Context().Done():
					return
				case <-ticker.C:
				}
			}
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
	if r.URL.Path == "/exeicon" {
		mu.Lock()
		g, ok := library[arg]
		mu.Unlock()
		if !ok {
			output.Encode("")
			return
		}
		output.Encode(executableIcon(g.File))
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
	command(w, r, arg)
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
 if len(os.Args)==3 && os.Args[1]=="--steam-view"{steamView(os.Args[2]);return}
 if len(os.Args)==4 && os.Args[1]=="--apply-update"{applyUpdate(os.Args[2],os.Args[3]);return}
	if len(os.Args) == 3 && os.Args[1] == "--pick" {
		p, err := nativePicker(os.Args[2] == "folder")
		if err != nil {
			fmt.Print(err)
			os.Exit(1)
		}
		fmt.Print(p)
		return
	}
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
	mu.Lock()
	refresh()
	mu.Unlock()
	go func() {
		for range time.Tick(5 * time.Minute) {
			mu.Lock()
			if !view.Busy {
				refresh()
			}
			mu.Unlock()
		}
	}()
	go func() {
		for range time.Tick(30 * time.Second) {
			if clients.Load() == 0 && !picking.Load() && time.Now().Unix()-lastSeen.Load() > 180 && mu.TryLock() {
				if time.Now().Unix()-lastSeen.Load() > 180 {
					os.Exit(0)
				}
				mu.Unlock()
			}
		}
	}()
	go func() { window("http://" + host); os.Exit(0) }()
	server := http.Server{Handler: http.HandlerFunc(serve), ReadHeaderTimeout: 5 * time.Second}
	server.Serve(l)
}
