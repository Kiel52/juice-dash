package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// The picker runs on its own STA in a short-lived helper. Cancelling the
// request closes even a shell dialog waiting on an unresponsive extension.
func pick(ctx context.Context, folder bool) (string, error) {
	exe, e := os.Executable()
	if e != nil {
		return "", e
	}
	mode := "file"
	if folder {
		mode = "folder"
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "--pick", mode)
	b, e := cmd.Output()
	if e != nil {
		return "", fmt.Errorf("O seletor do Windows foi interrompido. %s", b)
	}
	return string(b), nil
}

func dll(name string) *syscall.LazyDLL {
	return syscall.NewLazyDLL(filepath.Join(os.Getenv("SystemRoot"), "System32", name+".dll"))
}

var ole = dll("ole32")
var user = dll("user32")
var shell = dll("shell32")
var kernel = dll("kernel32")

type comObject struct{ methods *[32]uintptr }

//go:uintptrescapes
func (o *comObject) call(index int, args ...uintptr) uint32 {
	r, _, _ := syscall.SyscallN(o.methods[index], append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)...)
	runtime.KeepAlive(o)
	return uint32(r)
}
func wide(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }

func nativePicker(folder bool) (string, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	fail := func(hr uint32) (string, error) { return "", fmt.Errorf("Windows 0x%08X", hr) }
	hr, _, _ := ole.NewProc("CoInitializeEx").Call(0, 2)
	if int32(hr) < 0 {
		return fail(uint32(hr))
	}
	defer ole.NewProc("CoUninitialize").Call()
	// CLSID_FileOpenDialog and IID_IFileOpenDialog.
	class := syscall.GUID{Data1: 0xdc1c5a9c, Data2: 0xe88a, Data3: 0x4dde, Data4: [8]byte{0xa5, 0xa1, 0x60, 0xf8, 0x2a, 0x20, 0xae, 0xf7}}
	iid := syscall.GUID{Data1: 0xd57c7288, Data2: 0xd4ad, Data3: 0x4768, Data4: [8]byte{0xbe, 0x02, 0x9d, 0x96, 0x95, 0x32, 0xd9, 0x60}}
	var dialog *comObject
	hr, _, _ = ole.NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(&class)), 0, 1, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&dialog)))
	if int32(hr) < 0 {
		return fail(uint32(hr))
	}
	defer dialog.call(2)
	var opts uint32
	if h := dialog.call(10, uintptr(unsafe.Pointer(&opts))); h != 0 {
		return fail(h)
	}
	opts |= 0x40 | 0x800 | 0x02000000 // filesystem, existing path, no recent entries
	title := "Juice Dash • Selecione o executável"
	if folder {
		opts |= 0x20
		title = "Juice Dash • Escolha a pasta de jogos"
	} else {
		opts |= 0x1000
		filter := [2]*uint16{wide("Jogos (*.exe)"), wide("*.exe")}
		if h := dialog.call(4, 1, uintptr(unsafe.Pointer(&filter))); h != 0 {
			return fail(h)
		}
		runtime.KeepAlive(filter)
	}
	if h := dialog.call(9, uintptr(opts)); h != 0 {
		return fail(h)
	}
	caption := wide(title)
	dialog.call(17, uintptr(unsafe.Pointer(caption)))
	runtime.KeepAlive(caption)
	owner, _, _ := user.NewProc("GetForegroundWindow").Call()
	var captionBuf [512]uint16
	user.NewProc("GetWindowTextW").Call(owner, uintptr(unsafe.Pointer(&captionBuf[0])), uintptr(len(captionBuf)))
	if !strings.Contains(syscall.UTF16ToString(captionBuf[:]), "Juice Dash") {
		owner = 0
	}
	h := dialog.call(3, owner)
	if h == 0x800704c7 {
		return "", nil
	}
	if h != 0 {
		return fail(h)
	}
	var item *comObject
	if h := dialog.call(20, uintptr(unsafe.Pointer(&item))); h != 0 {
		return fail(h)
	}
	defer item.call(2)
	var path *uint16
	if h := item.call(5, 0x80058000, uintptr(unsafe.Pointer(&path))); h != 0 {
		return fail(h)
	}
	defer ole.NewProc("CoTaskMemFree").Call(uintptr(unsafe.Pointer(path)))
	n, _, _ := kernel.NewProc("lstrlenW").Call(uintptr(unsafe.Pointer(path)))
	return syscall.UTF16ToString(unsafe.Slice(path, int(n))), nil
}

type shellInfo struct {
	Size, Mask                        uint32
	Owner                             uintptr
	Verb, File, Parameters, Directory *uint16
	Show                              int32
	Instance, List                    uintptr
	Class                             *uint16
	ClassKey                          uintptr
	HotKey                            uint32
	Icon, Process                     uintptr
}

func shellOpen(target, dir, param string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := ole.NewProc("CoInitializeEx").Call(0, 2)
	if int32(hr) >= 0 {
		defer ole.NewProc("CoUninitialize").Call()
	}
	info := shellInfo{File: wide(target), Show: 1, Mask: 0x400 | 0x100 | 0x40}
	info.Size = uint32(unsafe.Sizeof(info))
	if dir != "" {
		info.Directory = wide(dir)
	}
	if param != "" {
		info.Parameters = wide(param)
	}
	ok, _, err := shell.NewProc("ShellExecuteExW").Call(uintptr(unsafe.Pointer(&info)))
	runtime.KeepAlive(info)
	if ok == 0 {
		return fmt.Errorf("O Windows não conseguiu abrir %s. %w", target, err)
	}
	if info.Process != 0 {
		defer syscall.CloseHandle(syscall.Handle(info.Process))
		if dir != "" {
			if status, _ := syscall.WaitForSingleObject(syscall.Handle(info.Process), 1100); status == 0 {
				var code uint32
				if syscall.GetExitCodeProcess(syscall.Handle(info.Process), &code) == nil && code != 0 {
					return fmt.Errorf("O processo encerrou logo após abrir (0x%08X). Confira o executável nos três pontos.", code)
				}
			}
		}
	}
	return nil
}
func launch(g Game) error {
	switch g.Store {
	case "Xbox":
		return shellOpen(filepath.Join(os.Getenv("SystemRoot"), "explorer.exe"), "", g.Target)
	case "Steam", "Epic Games":
		return shellOpen(g.Target, "", "")
	}
	if !executable(g.Target) {
		return fmt.Errorf("Arquivo não encontrado. Escolha outro executável nos três pontos.")
	}
	return shellOpen(g.Target, filepath.Dir(g.Target), "")
}
func fixedVolumes() []string {
	var roots []string
	for c := 'C'; c <= 'Z'; c++ {
		p := string(c) + ":\\"
		t, _, _ := kernel.NewProc("GetDriveTypeW").Call(uintptr(unsafe.Pointer(wide(p))))
		if t == 3 {
			roots = append(roots, p)
		}
	}
	return roots
}
func steamRoot() string {
	var key syscall.Handle
	if syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, wide(`Software\Valve\Steam`), 0, syscall.KEY_READ, &key) == nil {
		defer syscall.RegCloseKey(key)
		var buf [1024]uint16
		size := uint32(len(buf) * 2)
		if syscall.RegQueryValueEx(key, wide("SteamPath"), nil, nil, (*byte)(unsafe.Pointer(&buf[0])), &size) == nil {
			return filepath.Clean(syscall.UTF16ToString(buf[:]))
		}
	}
	return filepath.Join(os.Getenv("ProgramFiles(x86)"), "Steam")
}
func runningPaths(names map[string]bool, includeSteam bool) map[string]bool {
	active := map[string]bool{}
	snapshot, e := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if e != nil {
		return active
	}
	defer syscall.CloseHandle(snapshot)
	entry := syscall.ProcessEntry32{}
	entry.Size = uint32(unsafe.Sizeof(entry))
	query := kernel.NewProc("QueryFullProcessImageNameW")
	for err := syscall.Process32First(snapshot, &entry); err == nil; err = syscall.Process32Next(snapshot, &entry) {
		if !includeSteam && !names[strings.ToLower(syscall.UTF16ToString(entry.ExeFile[:]))] {
			continue
		}
		handle, err := syscall.OpenProcess(0x1000, false, entry.ProcessID)
		if err != nil {
			continue
		}
		var path [4096]uint16
		size := uint32(len(path))
		ok, _, _ := query.Call(uintptr(handle), 0, uintptr(unsafe.Pointer(&path[0])), uintptr(unsafe.Pointer(&size)))
		syscall.CloseHandle(handle)
		if ok != 0 {
			active[strings.ToLower(syscall.UTF16ToString(path[:]))] = true
		}
	}
	return active
}
