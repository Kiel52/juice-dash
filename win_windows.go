package main

import (
	"context"
	_ "embed"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	webview "github.com/jchv/go-webview2"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf16"
 "unsafe"
 "github.com/jchv/go-webview2/pkg/edge"
)

//go:embed scan.ps1
var scanScript string

func ps(code string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-STA", "-Command", "[Console]::OutputEncoding=[Text.UTF8Encoding]::new($false);"+code)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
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

//go:embed panel.ps1
var panelScript string
var panelMu sync.Mutex
var panelProcess *exec.Cmd

func openPanel() {
	panelMu.Lock()
	defer panelMu.Unlock()
	if panelProcess != nil {
		return
	}
	path := filepath.Join(os.TempDir(), "JuiceDash-panel.ps1")
	if os.WriteFile(path, []byte(panelScript), 0600) != nil {
		return
	}
	u := utf16.Encode([]rune(panelScript))
	b := make([]byte, len(u)*2)
	for i, v := range u {
		binary.LittleEndian.PutUint16(b[i*2:], v)
	}
	cmd := exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-STA", "-EncodedCommand", base64.StdEncoding.EncodeToString(b))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	if cmd.Start() != nil {
		return
	}
	panelProcess = cmd
	go func() { cmd.Wait(); panelMu.Lock(); panelProcess = nil; panelMu.Unlock() }()
}
func window(url string) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	w := webview.NewWithOptions(webview.WebViewOptions{WindowOptions: webview.WindowOptions{Title: "Juice Dash", Width: 1280, Height: 800, Center: true}})
	if w == nil {
		shellOpen(url, "", "")
		return
	}
	defer w.Destroy()
	h := uintptr(w.Window())
	u := syscall.NewLazyDLL("user32.dll")
 exe,_:=os.Executable()
 ep,_:=syscall.UTF16PtrFromString(exe)
 var large,small uintptr
 syscall.NewLazyDLL("shell32.dll").NewProc("ExtractIconExW").Call(uintptr(unsafe.Pointer(ep)),0,uintptr(unsafe.Pointer(&large)),uintptr(unsafe.Pointer(&small)),1)
 if large!=0{u.NewProc("SendMessageW").Call(h,0x80,1,large)}
 if small!=0{u.NewProc("SendMessageW").Call(h,0x80,0,small);u.NewProc("SendMessageW").Call(h,0x80,2,small)}

	get := u.NewProc("GetWindowLongW")
	set := u.NewProc("SetWindowLongW")
	style, _, _ := get.Call(h, uintptr(^uint32(15)))
	set.Call(h, uintptr(^uint32(15)), style&^uintptr(0x00C40000))
	u.NewProc("SetWindowPos").Call(h, 0, 0, 0, 0, 0, 0x27)
	show := u.NewProc("ShowWindow")
	var steam *edge.Chromium
 var child uintptr
 var visible bool
 resizeSteam:=func(){
 if child==0{return}
 var rect [4]int32
 u.NewProc("GetClientRect").Call(h,uintptr(unsafe.Pointer(&rect[0])))
 dpi,_,_:=u.NewProc("GetDpiForWindow").Call(h);if dpi==0{dpi=96}
 top:=int32(150*dpi/96);margin:=int32(24*dpi/96);if rect[3]<=top{return}
 u.NewProc("SetWindowPos").Call(child,0,uintptr(margin),uintptr(top),uintptr(rect[2]-2*margin),uintptr(rect[3]-top-margin),0x10)
 gdi:=syscall.NewLazyDLL("gdi32.dll")
 radius:=uintptr(22*dpi/96)
 region,_,_:=gdi.NewProc("CreateRoundRectRgn").Call(0,0,uintptr(rect[2]-2*margin+1),uintptr(rect[3]-top-margin+1),radius,radius)
 if region!=0{ok,_,_:=u.NewProc("SetWindowRgn").Call(child,region,1);if ok==0{gdi.NewProc("DeleteObject").Call(region)}}
 if steam!=nil{steam.Resize()}
 }
 w.Bind("juiceSteamOpen",func(link string){
 if !strings.HasPrefix(link,"https://steamcommunity.com/"){return}
 w.Dispatch(func(){
 if steam==nil{
 cls,_:=syscall.UTF16PtrFromString("STATIC")
 child,_,_=u.NewProc("CreateWindowExW").Call(0,uintptr(unsafe.Pointer(cls)),0,0x46000000,0,120,100,100,h,0,0,0)
 if child==0{return}
 steam=edge.NewChromium();steam.DataPath=filepath.Join(os.Getenv("APPDATA"),"JuiceDash","SteamWebView")
 steam.MessageCallback=func(string){}
 if !steam.Embed(child){u.NewProc("DestroyWindow").Call(child);child=0;steam=nil;return}
 }
 visible=true;resizeSteam();show.Call(child,5);steam.Show();steam.Navigate(link)
 })
 })
 w.Bind("juiceSteamHide",func(){w.Dispatch(func(){visible=false;if child!=0{show.Call(child,0);steam.Hide()}})})
 w.Bind("juiceSteamResize",func(){w.Dispatch(func(){if visible{resizeSteam()}})})
 w.Bind("juiceCheckUpdate", checkUpdate)
	w.Bind("juiceUpdateStatus", updateStatus)
	w.Bind("juiceInstallUpdate", installUpdate)
	w.Bind("juiceDrag", func() { u.NewProc("ReleaseCapture").Call(); u.NewProc("PostMessageW").Call(h, 0xA1, 2, 0) })
	w.Bind("juiceClose", func() { go func() { time.Sleep(100 * time.Millisecond); os.Exit(0) }() })
	w.Bind("juiceMin", func() { show.Call(h, 6) })
	w.Bind("juiceMax", func() {
		v, _, _ := u.NewProc("IsZoomed").Call(h)
		if v != 0 {
			show.Call(h, 9)
		} else {
			show.Call(h, 3)
		}
	})
	w.Init(`window.addEventListener('DOMContentLoaded',()=>{const bar=document.createElement('div');bar.style.cssText='position:fixed;top:0;right:0;z-index:2147483647;display:flex;background:#171717;border-radius:0 0 0 8px';[['−',juiceMin],['□',juiceMax],['×',juiceClose]].forEach(([t,f])=>{const b=document.createElement('button');b.textContent=t;b.style.cssText='width:42px;height:32px;background:transparent;color:white;border:0;font-size:20px;cursor:pointer';b.onclick=()=>f();bar.appendChild(b)});document.body.appendChild(bar);document.addEventListener('mousedown',e=>{if(e.button===0&&e.target.closest('header')&&!e.target.closest('button,input,a,select'))juiceDrag()})});`)
	go func() {
		key := u.NewProc("GetAsyncKeyState")
		held := false
		for range time.Tick(50 * time.Millisecond) {
			alt, _, _ := key.Call(18)
			f2, _, _ := key.Call(113)
			down := alt&0x8000 != 0 && f2&0x8000 != 0
			if down && !held {
				openPanel()
			}
			held = down
		}
	}()

	w.Navigate(url)
	w.Run()
}

func steamView(link string){
 if !strings.HasPrefix(link,"https://steamcommunity.com/"){return}
 runtime.LockOSThread();defer runtime.UnlockOSThread()
 w:=webview.NewWithOptions(webview.WebViewOptions{DataPath:filepath.Join(os.Getenv("APPDATA"),"JuiceDash","SteamWebView"),WindowOptions:webview.WindowOptions{Title:"Juice Dash - Steam",Width:1080,Height:760,Center:true}})
 if w==nil{return};defer w.Destroy()
 w.Navigate(link);w.Run()
}
