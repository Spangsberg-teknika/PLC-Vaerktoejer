//go:build windows

package main

// .plc-filtype (ikon + dobbeltklik), ét program ad gangen, og papirkurv.

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows/registry"
)

var (
	kernel32         = syscall.NewLazyDLL("kernel32.dll")
	shell32          = syscall.NewLazyDLL("shell32.dll")
	procCreateMutex  = kernel32.NewProc("CreateMutexW")
	procWaitSingle   = kernel32.NewProc("WaitForSingleObject")
	procSHChange     = shell32.NewProc("SHChangeNotify")
	procSHFileOp     = shell32.NewProc("SHFileOperationW")
	procAllowSetFG   = user32.NewProc("AllowSetForegroundWindow")
	procSetFG        = user32.NewProc("SetForegroundWindow")
	procIsIconic     = user32.NewProc("IsIconic")
)

const progID = "PLCVaerktoejer.Projekt"

func requestFile() string { return filepath.Join(appDataDir, "aabn-anmodning.txt") }

func registerFileType(exe string) {
	set := func(path, name, val string) (changed bool) {
		k, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Classes\`+path, registry.SET_VALUE|registry.QUERY_VALUE)
		if err != nil {
			return false
		}
		defer k.Close()
		if old, _, err := k.GetStringValue(name); err == nil && old == val {
			return false
		}
		return k.SetStringValue(name, val) == nil
	}
	c := false
	c = set(".plc", "", progID) || c
	c = set(`.plc\OpenWithProgids`, progID, "") || c
	c = set(progID, "", "PLC Værktøjer-projekt") || c
	c = set(progID+`\DefaultIcon`, "", `"`+exe+`",-2`) || c
	c = set(progID+`\shell\open\command`, "", `"`+exe+`" "%1"`) || c
	if c {
		procSHChange.Call(0x08000000, 0, 0, 0) // SHCNE_ASSOCCHANGED
	}
}

// singleInstance: true = vi er det eneste program. Efter en opdatering venter vi på, at den gamle lukker.
func singleInstance(updated bool) bool {
	h, _, err := procCreateMutex.Call(0, 0, uintptr(unsafe.Pointer(u16(`Local\PLCVaerktoejer`))))
	if h == 0 {
		return true
	}
	if errors.Is(err, syscall.Errno(183)) { // ERROR_ALREADY_EXISTS
		if !updated {
			return false
		}
		procWaitSingle.Call(h, 15000)
	}
	return true
}

// handOff: et andet vindue kører allerede – bed det åbne filen (eller bare komme frem).
func handOff(path string) {
	_ = os.MkdirAll(appDataDir, 0o755)
	_ = writeAtomic(requestFile(), []byte(path))
	procAllowSetFG.Call(uintptr(0xFFFFFFFF)) // ASFW_ANY
}

func pollRequests(hwnd uintptr, open func(string)) {
	for {
		time.Sleep(400 * time.Millisecond)
		b, err := os.ReadFile(requestFile())
		if err != nil {
			continue
		}
		_ = os.Remove(requestFile())
		if r, _, _ := procIsIconic.Call(hwnd); r != 0 {
			procShowWindow.Call(hwnd, 9) // SW_RESTORE
		}
		procSetFG.Call(hwnd)
		if p := strings.TrimSpace(string(b)); p != "" {
			open(p)
		}
	}
}

type shFileOp struct {
	hwnd      uintptr
	wFunc     uint32
	pFrom     *uint16
	pTo       *uint16
	fFlags    uint16
	aborted   int32
	nameMaps  uintptr
	progTitle *uint16
}

// trash: læg en projektfil i papirkurven (kun .plc og .json)
func trash(hwnd uintptr, path string) error {
	ext := strings.ToLower(filepath.Ext(path))
	if ext != ".plc" && ext != ".json" {
		return errors.New("kun projektfiler kan slettes herfra")
	}
	if _, err := os.Stat(path); err != nil {
		return errors.New("filen findes ikke")
	}
	from := append(syscall.StringToUTF16(path), 0) // dobbelt-nul
	op := shFileOp{hwnd: hwnd, wFunc: 3, pFrom: &from[0], fFlags: 0x0040 | 0x0010 | 0x0004 | 0x0400}
	r, _, _ := procSHFileOp.Call(uintptr(unsafe.Pointer(&op)))
	if r != 0 || op.aborted != 0 {
		return errors.New("Windows kunne ikke flytte filen til papirkurven")
	}
	return nil
}
