package main

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var kv = regexp.MustCompile(`"([^"]+)"\s*"([^"]*)"`)

func manifests(steam, epic string) []Game {
	var out []Game
	if steam != "" {
		dirs := []string{steam}
		b, _ := os.ReadFile(filepath.Join(steam, "steamapps", "libraryfolders.vdf"))
		for _, m := range kv.FindAllStringSubmatch(string(b), -1) {
			if strings.EqualFold(m[1], "path") {
				dirs = append(dirs, strings.ReplaceAll(m[2], `\\`, `\`))
			}
		}
		seen := map[string]bool{}
		for _, root := range dirs {
			dir := filepath.Join(root, "steamapps")
			if seen[strings.ToLower(dir)] {
				continue
			}
			seen[strings.ToLower(dir)] = true
			entries, _ := os.ReadDir(dir)
			for _, entry := range entries {
				name := entry.Name()
				if !strings.HasPrefix(name, "appmanifest_") || !strings.HasSuffix(name, ".acf") {
					continue
				}
				b, _ := os.ReadFile(filepath.Join(dir, name))
				fields := map[string]string{}
				for _, m := range kv.FindAllStringSubmatch(string(b), -1) {
					fields[strings.ToLower(m[1])] = m[2]
				}
				id := fields["appid"]
				state, _ := strconv.Atoi(fields["stateflags"])
				if !digits.MatchString(id) || id == "228980" || state&4 == 0 {
					continue
				}
				g := Game{Name: fields["name"], Store: "Steam", Steam: id, Target: "steam://rungameid/" + id}
				if sub := fields["installdir"]; filepath.IsLocal(sub) {
					g.Root = filepath.Join(dir, "common", sub)
				}
				out = append(out, g)
			}
		}
	}
	valid := regexp.MustCompile(`^[\w.-]+$`)
	files, _ := os.ReadDir(epic)
	for _, f := range files {
		if !strings.EqualFold(filepath.Ext(f.Name()), ".item") {
			continue
		}
		var item struct {
			DisplayName, AppName, InstallLocation, LaunchExecutable string
			BIsIncompleteInstall                                    bool
		}
		raw, _ := os.ReadFile(filepath.Join(epic, f.Name()))
		if json.Unmarshal([]byte(strings.TrimPrefix(string(raw), "\ufeff")), &item) != nil || item.BIsIncompleteInstall || !valid.MatchString(item.AppName) || !filepath.IsLocal(item.LaunchExecutable) {
			continue
		}
		if dir, err := os.Stat(item.InstallLocation); err != nil || !dir.IsDir() {
			continue
		}
		out = append(out, Game{Name: item.DisplayName, Store: "Epic Games", Target: "com.epicgames.launcher://apps/" + item.AppName + "?action=launch&silent=true", File: filepath.Join(item.InstallLocation, item.LaunchExecutable)})
	}
	return out
}

var blocked = regexp.MustCompile(`(?i)^(?:windows|appdata|programdata|\$recycle.bin|system volume information|_?commonredist|redist|directx|__installer|prereqs|prerequisites|easyanticheat|dotnet|support|node_modules|\.git|windowsapps|engine|extras)$`)
var unsuitable = regexp.MustCompile(`(?i)crashreport|crashpad|uninstall|unins[0-9]|anti.?cheat|unitycrash|webhelper|diagnostic|benchmark|redistributable|installer|updater|dedicatedserver|_server\.exe|vc_redist|errorreport`)
var cleanName = regexp.MustCompile(`(?i)(-win(32|64))?(-shipping|[-_]x64|[-_]win64)$`)

func candidate(name string) bool {
	return strings.EqualFold(filepath.Ext(name), ".exe") && !skip.MatchString(name) && !unsuitable.MatchString(name)
}
func commonFolders() []string {
	var roots []string
	for _, v := range fixedVolumes() {
		for _, n := range []string{"Games", "Jogos", "GOG Games", "EA Games", "Ubisoft Games", "Battle.net Games", "Riot Games", "PC Games", "Meus Jogos", "SteamLibrary/steamapps/common", "Epic Games", "Program Files/Epic Games", "Program Files/EA Games", "Program Files (x86)/Origin Games", "Program Files (x86)/Ubisoft/Ubisoft Game Launcher/games", "Program Files (x86)/Steam/steamapps/common", "Program Files (x86)/GOG Galaxy/Games"} {
			roots = append(roots, filepath.Join(v, n))
		}
	}
	return roots
}
func discover(roots []string, known []Game) []Game {
	skipRoot := map[string]bool{}
	for _, g := range known {
		if g.Root != "" {
			skipRoot[strings.ToLower(g.Root)] = true
		}
	}
	var result []Game
	for _, root := range roots {
		entries, _ := os.ReadDir(root)
		for _, entry := range entries {
			path := filepath.Join(root, entry.Name())
			if entry.Type()&fs.ModeSymlink != 0 {
				continue
			}
			if !entry.IsDir() {
				if candidate(entry.Name()) {
					result = append(result, localGame(path, "Detectado"))
				}
				continue
			}
			if blocked.MatchString(entry.Name()) || skipRoot[strings.ToLower(path)] {
				continue
			}
			// Prefer a title match and a game's own launcher over auxiliary tools.
			best := ""
			score := -1
			filepath.WalkDir(path, func(p string, d fs.DirEntry, err error) error {
				if err != nil || d.Type()&fs.ModeSymlink != 0 {
					return nil
				}
				depth := strings.Count(p[len(path):], string(filepath.Separator))
				if d.IsDir() {
					if depth > 6 || blocked.MatchString(d.Name()) {
						return fs.SkipDir
					}
					return nil
				}
				if !candidate(d.Name()) || !d.Type().IsRegular() {
					return nil
				}
				info, e := d.Info()
				if e != nil {
					return nil
				}
				rank := 10 - depth
				n := strings.ToLower(strings.TrimSuffix(d.Name(), filepath.Ext(d.Name())))
				if strings.EqualFold(n, entry.Name()) {
					rank += 50
				}
				if strings.Contains(n, "shipping") {
					rank += 15
				}
				if info.Size() > 5<<20 {
					rank += 10
				}
				if strings.Contains(n, "launcher") {
					rank += 3
				}
				if rank > score {
					best = p
					score = rank
				}
				return nil
			})
			if best != "" {
				result = append(result, Game{Name: entry.Name(), Store: "Detectado", Target: best, File: best})
			}
		}
	}
	return result
}
