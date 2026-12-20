package main

import (
	_ "embed"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

//go:embed scan.ps1
var scanScript string

func ps(code string) (string, error) {
	cmd := exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-STA", "-Command", "[Console]::OutputEncoding=[Text.UTF8Encoding]::new($false);"+code)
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
func pick(folder bool) (string, error) {
	code := "$d=New-Object Windows.Forms.OpenFileDialog;$d.Filter='Jogos (*.exe)|*.exe';"
	if folder {
		code = "$d=New-Object Windows.Forms.FolderBrowserDialog;$d.ShowNewFolderButton=$false;"
	}
	return ps("Add-Type -AssemblyName System.Windows.Forms;" + code + "$w=New-Object Windows.Forms.Form;$w.TopMost=$true;if($d.ShowDialog($w) -eq 'OK'){if($d.FileName){$d.FileName}else{$d.SelectedPath}};$w.Dispose()")
}
func launch(g Game) error {
	if g.Store == "Xbox" {
		return exec.Command(filepath.Join(os.Getenv("SystemRoot"), "explorer.exe"), g.Target).Start()
	}
	if g.Store == "Steam" || g.Store == "Epic Games" {
		return openURL(g.Target)
	}
	cmd := exec.Command(g.Target)
	cmd.Dir = filepath.Dir(g.Target)
	return cmd.Start()
}
func openURL(url string) error {
	return exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "rundll32.exe"), "url.dll,FileProtocolHandler", url).Start()
}
func window(url string) {
	for _, v := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
		path := filepath.Join(os.Getenv(v), "Microsoft", "Edge", "Application", "msedge.exe")
		if filepath.IsAbs(path) && exec.Command(path, "--app="+url).Start() == nil {
			return
		}
	}
	openURL(url)
}
