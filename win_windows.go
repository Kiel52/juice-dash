package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

//go:embed scan.ps1
var scanScript string

func ps(code string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-STA", "-Command", "[Console]::OutputEncoding=[Text.UTF8Encoding]::new($false);"+code)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	b, e := cmd.Output()
	return strings.TrimSpace(string(b)), e
}
func stores() ([]Game, error) {
	data, e := ps(scanScript)
	var games []Game
	if e == nil {
		e = json.Unmarshal([]byte(data), &games)
	}
	return games, e
}
func window(url string) {
	for _, v := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
		path := filepath.Join(os.Getenv(v), "Microsoft", "Edge", "Application", "msedge.exe")
		if filepath.IsAbs(path) && exec.Command(path, "--app="+url).Start() == nil {
			return
		}
	}
	shellOpen(url, "", "")
}
