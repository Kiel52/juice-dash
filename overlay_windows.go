package main

import (
	"encoding/base64"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unicode/utf16"
)

func overlayNotice(name string) {
	script := `Add-Type -AssemblyName System.Windows.Forms,System.Drawing
$f=New-Object Windows.Forms.Form
$f.FormBorderStyle='None';$f.ShowInTaskbar=$false;$f.TopMost=$true;$f.BackColor=[Drawing.Color]::FromArgb(24,29,33);$f.Size=New-Object Drawing.Size(400,120);$f.StartPosition='Manual'
$a=[Windows.Forms.Screen]::PrimaryScreen.WorkingArea;$f.Location=New-Object Drawing.Point(($a.Right-420),($a.Top+20))
$l=New-Object Windows.Forms.Label;$l.Dock='Fill';$l.Padding=New-Object Windows.Forms.Padding(16);$l.ForeColor=[Drawing.Color]::Aquamarine;$l.Font=New-Object Drawing.Font('Segoe UI Semibold',12);$l.Text="Juice Dash` + "\x60n" + `Iniciando: "+[Text.Encoding]::UTF8.GetString([Convert]::FromBase64String('` + base64.StdEncoding.EncodeToString([]byte(name)) + `'))+"` + "\x60n" + `Alt + F2  |  Abrir painel";$f.Controls.Add($l)
$t=New-Object Windows.Forms.Timer;$t.Interval=6000;$t.Add_Tick({$t.Stop();$f.Close()});$t.Start();[void]$f.ShowDialog()`
	u := utf16.Encode([]rune(script))
	b := make([]byte, len(u)*2)
	for i, v := range u {
		binary.LittleEndian.PutUint16(b[i*2:], v)
	}
	cmd := exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-STA", "-EncodedCommand", base64.StdEncoding.EncodeToString(b))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if cmd.Start() == nil {
		go cmd.Wait()
	}
}
