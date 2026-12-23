package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
)

const version = "v0.2.2"

type releaseAsset struct {
	Name   string
	Digest string
	URL    string `json:"browser_download_url"`
	Size   int64
}
type releaseInfo struct {
	Tag    string `json:"tag_name"`
	Assets []releaseAsset
}

func latestRelease() (releaseInfo, error) {
	var v releaseInfo
	r, e := client.Get("https://api.github.com/repos/Kiel52/juice-dash/releases/latest")
	if e != nil {
		return v, e
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return v, fmt.Errorf("GitHub: %s", r.Status)
	}
	e = json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&v)
	return v, e
}

var updating atomic.Bool

func newer(tag string) bool {
	a := strings.Split(strings.TrimPrefix(tag, "v"), ".")
	b := strings.Split(strings.TrimPrefix(version, "v"), ".")
	if len(a) != 3 {
		return false
	}
	for i := 0; i < 3; i++ {
		x, e := strconv.Atoi(a[i])
		if e != nil || x < 0 {
			return false
		}
		y, _ := strconv.Atoi(b[i])
		if x != y {
			return x > y
		}
	}
	return false
}
func updateStatus() map[string]interface{} {
	v, e := latestRelease()
	m := map[string]interface{}{"installed": version, "available": false}
	if e != nil {
		m["error"] = e.Error()
		return m
	}
	m["latest"] = v.Tag
	m["available"] = newer(v.Tag)
	return m
}
func checkUpdate() string {
	v, e := latestRelease()
	if e != nil {
		return e.Error()
	}
	return "Instalada: " + version + " | GitHub: " + v.Tag
}
func installUpdate() string {
	if !updating.CompareAndSwap(false, true) {
		return "Atualizacao em andamento"
	}
	defer updating.Store(false)
	v, e := latestRelease()
	if e != nil {
		return e.Error()
	}
	if !newer(v.Tag) {
		return "Versao atualizada"
	}
	var a releaseAsset
	for _, x := range v.Assets {
		if x.Name == "JuiceDash.exe" {
			a = x
			break
		}
	}
	if !strings.HasPrefix(a.URL, "https://github.com/Kiel52/juice-dash/releases/download/") || !strings.HasPrefix(a.Digest, "sha256:") || a.Size <= 0 || a.Size > 100<<20 {
		return "Release sem executavel verificavel"
	}
	exe, e := os.Executable()
	if e != nil {
		return e.Error()
	}
	stage := exe + ".new"
	f, e := os.Create(stage)
	if e != nil {
		return e.Error()
	}
	defer f.Close()
	hc := http.Client{Timeout: 5 * time.Minute}
	resp, e := hc.Get(a.URL)
	if e != nil {
		return e.Error()
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return resp.Status
	}
	h := sha256.New()
	n, e := io.Copy(io.MultiWriter(f, h), io.LimitReader(resp.Body, a.Size+1))
	f.Close()
	if e != nil || n != a.Size || fmt.Sprintf("sha256:%x", h.Sum(nil)) != a.Digest {
		os.Remove(stage)
		return "Falha na verificacao SHA256"
	}
	helper := filepath.Join(os.TempDir(), "JuiceDash-update.exe")
	b, e := os.ReadFile(exe)
	if e != nil {
		return e.Error()
	}
	if e = os.WriteFile(helper, b, 0700); e != nil {
		return e.Error()
	}
	cmd := exec.Command(helper, "--apply-update", exe, stage)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	if e = cmd.Start(); e != nil {
		return e.Error()
	}
	go func() { time.Sleep(time.Second); os.Exit(0) }()
	return "Verificado. Reiniciando..."
}
func applyUpdate(exe, stage string) {
	backup := exe + ".bak"
	for i := 0; i < 40; i++ {
		os.Remove(backup)
		if os.Rename(exe, backup) == nil {
			if os.Rename(stage, exe) != nil {
				os.Rename(backup, exe)
			}
			if e := exec.Command(exe).Start(); e != nil {
				os.Remove(exe)
				os.Rename(backup, exe)
				exec.Command(exe).Start()
			}
			return
		}
		time.Sleep(250 * time.Millisecond)
	}
}
