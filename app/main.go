//go:build windows

package main

import (
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
)

//go:embed shell.html
var shellPage string

//go:embed fd.html
var fdPage string

//go:embed ss.html
var ssPage string

//go:embed skin.css
var skinCSS string

//go:embed split.js
var splitJS string

//go:embed info.js
var infoJS string

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	comdlg32 = syscall.NewLazyDLL("comdlg32.dll")

	procMessageBox  = user32.NewProc("MessageBoxW")
	procShowWindow  = user32.NewProc("ShowWindow")
	procSetDpiCtx   = user32.NewProc("SetProcessDpiAwarenessContext")
	procGetSaveName = comdlg32.NewProc("GetSaveFileNameW")
	procGetOpenName = comdlg32.NewProc("GetOpenFileNameW")
)

type openFileName struct {
	lStructSize       uint32
	hwndOwner         uintptr
	hInstance         uintptr
	lpstrFilter       *uint16
	lpstrCustomFilter *uint16
	nMaxCustFilter    uint32
	nFilterIndex      uint32
	lpstrFile         *uint16
	nMaxFile          uint32
	lpstrFileTitle    *uint16
	nMaxFileTitle     uint32
	lpstrInitialDir   *uint16
	lpstrTitle        *uint16
	Flags             uint32
	nFileOffset       uint16
	nFileExtension    uint16
	lpstrDefExt       *uint16
	lCustData         uintptr
	lpfnHook          uintptr
	lpTemplateName    *uint16
	pvReserved        uintptr
	dwReserved        uint32
	FlagsEx           uint32
}

const (
	ofnOverwritePrompt = 0x2
	ofnNoChangeDir     = 0x8
	ofnPathMustExist   = 0x800
	ofnFileMustExist   = 0x1000
	ofnExplorer        = 0x80000
)

func u16(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }

func filter(desc, pattern string) *uint16 {
	b := syscall.StringToUTF16(desc)
	b = append(b, syscall.StringToUTF16(pattern)...)
	b = append(b, 0)
	return &b[0]
}

// kind: png, plc, json, version
func fileDialog(owner uintptr, save bool, name, kind string) string {
	buf := make([]uint16, 1024)
	copy(buf, syscall.StringToUTF16(name))
	desc, pat, def := "Fil (*."+kind+")", "*."+kind, kind
	switch kind {
	case "png":
		desc = "PNG-billede (*.png)"
	case "plc":
		desc = "PLC-projekt (*.plc)"
		if !save {
			pat = "*.plc;*.json"
		}
	case "json":
		desc = "Projektfil (*.json)"
	case "version":
		desc, pat, def = "Opdateringsfil (version.json)", "version.json", "json"
	}
	ofn := openFileName{
		hwndOwner:    owner,
		lpstrFilter:  filter(desc, pat),
		nFilterIndex: 1,
		lpstrFile:    &buf[0],
		nMaxFile:     uint32(len(buf)),
		lpstrDefExt:  u16(def),
		Flags:        ofnExplorer | ofnNoChangeDir | ofnPathMustExist,
	}
	ofn.lStructSize = uint32(unsafe.Sizeof(ofn))
	proc := procGetOpenName
	if save {
		ofn.Flags |= ofnOverwritePrompt
		ofn.lpstrTitle = u16("Gem som")
		proc = procGetSaveName
	} else {
		ofn.Flags |= ofnFileMustExist
		ofn.lpstrTitle = u16("Åbn projekt")
		if kind == "version" {
			ofn.lpstrTitle = u16(`Find version.json i gruppemappen (M5\PLC\PLC Værktøjer)`)
		}
	}
	r, _, _ := proc.Call(uintptr(unsafe.Pointer(&ofn)))
	if r == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

func msgBox(text string) {
	procMessageBox.Call(0, uintptr(unsafe.Pointer(u16(text))), uintptr(unsafe.Pointer(u16(appName))), 0x10)
}

func setDPI() {
	if procSetDpiCtx.Find() == nil {
		procSetDpiCtx.Call(^uintptr(3)) // -4 = PER_MONITOR_AWARE_V2
	}
}

func writeAtomic(path string, data []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Værktøjssiderne får fælles forspil (lager/genveje) og til sidst skin, trækkant og info-ikoner.
const prelude = `<script>(function(){try{var P=window.top;document.documentElement.setAttribute('data-theme','light');if(P&&P!==window){
if(P.__plcLS)Object.defineProperty(window,'localStorage',{value:P.__plcLS,configurable:true});
['plcSaveFile','plcOpenFile'].forEach(function(k){if(P[k])window[k]=function(){return P[k].apply(P,arguments)}});
window.addEventListener('keydown',function(e){var k=e.key.toLowerCase();if(e.ctrlKey&&(k==='s'||e.key==='Tab')&&P.plcShellKey)P.plcShellKey(e)},true);
}}catch(e){}})();</script>`

func toolPage(page string) string {
	if i := strings.Index(page, "<head>"); i >= 0 {
		page = page[:i+6] + prelude + page[i+6:]
	} else {
		page = prelude + page
	}
	tail := "<style>" + skinCSS + "</style><script>" + splitJS + "</script><script>" + infoJS + "</script>"
	if i := strings.LastIndex(page, "</body>"); i >= 0 {
		return page[:i] + tail + page[i:]
	}
	return page + tail
}

func main() {
	setDPI()
	appDataDir = filepath.Join(os.Getenv("APPDATA"), "PLC-Vaerktoejer")
	_ = os.MkdirAll(appDataDir, 0o755)
	storeFile := filepath.Join(appDataDir, "gemt-data.json")

	updated, startFile := false, ""
	for _, a := range os.Args[1:] {
		if a == "--opdateret" {
			updated = true
		} else if ext := strings.ToLower(filepath.Ext(a)); ext == ".plc" || ext == ".json" {
			if p, err := filepath.Abs(a); err == nil {
				startFile = p
			}
		}
	}
	if !singleInstance(updated) {
		handOff(startFile)
		return
	}
	exe := exePath()
	cleanupOld()
	registerFileType(exe)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		msgBox("Programmet kunne ikke starte:\n" + err.Error())
		return
	}
	fd, ss := toolPage(fdPage), toolPage(ssPage)
	go http.Serve(ln, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		switch r.URL.Path {
		case "/":
			w.Write([]byte(shellPage))
		case "/fd":
			w.Write([]byte(fd))
		case "/ss":
			w.Write([]byte(ss))
		default:
			http.NotFound(w, r)
		}
	}))

	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		AutoFocus: true,
		DataPath:  filepath.Join(os.Getenv("LOCALAPPDATA"), "PLC-Vaerktoejer"),
		WindowOptions: webview2.WindowOptions{
			Title:  appName,
			Width:  1500,
			Height: 950,
			IconId: 1,
			Center: true,
		},
	})
	if w == nil {
		msgBox("Programmet kræver \"Microsoft Edge WebView2 Runtime\", som normalt følger med Windows 10/11.\n\nHent den gratis hos Microsoft (søg efter \"WebView2 Runtime\") og prøv igen.")
		return
	}
	defer w.Destroy()
	hwnd := uintptr(w.Window())
	procShowWindow.Call(hwnd, 3) // maksimeret
	installCloseGuard(hwnd)

	// Gemte data (alle værktøjer + projekt-info). Første gang: hent fra den gamle Funktionsdiagram-app.
	saved := "{}"
	if b, err := os.ReadFile(storeFile); err == nil && json.Valid(b) {
		saved = string(b)
	} else if b, err := os.ReadFile(filepath.Join(os.Getenv("APPDATA"), "PLC-Funktionsdiagram", "gemt-diagram.json")); err == nil && json.Valid(b) {
		saved = string(b)
	}

	jsStr := func(s string) string { b, _ := json.Marshal(s); return string(b) }
	w.Bind("plcStore", func(data string) error {
		if !json.Valid([]byte(data)) {
			return errors.New("ugyldige data")
		}
		return writeAtomic(storeFile, []byte(data))
	})
	w.Bind("plcSaveFile", func(name, b64 string) (string, error) {
		data, err := base64.StdEncoding.DecodeString(b64)
		if err != nil {
			return "", err
		}
		ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(name)), ".")
		path := fileDialog(hwnd, true, name, ext)
		if path == "" {
			return "", nil
		}
		return path, os.WriteFile(path, data, 0o644)
	})
	w.Bind("plcOpenFile", func() (string, error) {
		path := fileDialog(hwnd, false, "", "json")
		if path == "" {
			return "", nil
		}
		b, err := os.ReadFile(path)
		return string(b), err
	})
	w.Bind("plcPickSavePath", func(name string) string { return fileDialog(hwnd, true, name, "plc") })
	w.Bind("plcOpenProject", func() (string, error) {
		path := fileDialog(hwnd, false, "", "plc")
		if path == "" {
			return "", nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		out, _ := json.Marshal(map[string]string{"text": string(b), "path": path})
		return string(out), nil
	})
	w.Bind("plcReadFile", func(path string) (string, error) {
		b, err := os.ReadFile(path)
		return string(b), err
	})
	w.Bind("plcWriteFile", func(path, text string) error { return writeAtomic(path, []byte(text)) })
	w.Bind("plcExists", func(list string) string {
		var l []string
		_ = json.Unmarshal([]byte(list), &l)
		res := make([]bool, len(l))
		for i, p := range l {
			_, err := os.Stat(p)
			res[i] = err == nil
		}
		b, _ := json.Marshal(res)
		return string(b)
	})
	w.Bind("plcTrashFile", func(path string) error { return trash(hwnd, path) })
	// Opdatering: tjek og hentning kører i baggrunden; vinduet spørger selv efter svaret (poll).
	// Luk med X: vinduet melder ikke-gemte ændringer og spørger selv, når X er trykket.
	w.Bind("plcSetDirty", func(d bool) { setDirty(d) })
	w.Bind("plcClosePoll", func() string { return closePoll() })
	w.Bind("plcCloseNow", func() { closeNow() })
	w.Bind("plcCheckStart", func() string { checkJob.start(checkUpdate); return "" })
	w.Bind("plcCheckPoll", func() string { return checkJob.poll() })
	w.Bind("plcApplyStart", func() string { applyJob.start(applyResult); return "" })
	w.Bind("plcApplyPoll", func() string { return applyJob.poll() })

	initJS := `;(function(){var d=` + saved + `;if(!d||typeof d!=='object')d={};
var save=function(){try{window.plcStore&&window.plcStore(JSON.stringify(d))}catch(e){}try{window.__plcOnChange&&window.__plcOnChange()}catch(e){}};
var st={getItem:function(k){return Object.prototype.hasOwnProperty.call(d,k)?d[k]:null},
setItem:function(k,v){d[k]=String(v);save()},removeItem:function(k){delete d[k];save()},
clear:function(){d={};save()},key:function(i){return Object.keys(d)[i]||null},
get length(){return Object.keys(d).length}};
if(window!==window.top){try{if(window.top.__plcLS)st=window.top.__plcLS}catch(e){}}
window.__plcLS=st;try{Object.defineProperty(window,'localStorage',{value:st,configurable:true})}catch(e){}})();`
	initJS += "window.__plcVersion=" + jsStr(AppVersion) + ";"
	if startFile != "" {
		js, _ := json.Marshal(startFile)
		initJS += "window.__plcOpenAtStart=" + string(js) + ";"
	}
	w.Init(initJS)

	go pollRequests(hwnd, func(p string) {
		js, _ := json.Marshal(p)
		w.Dispatch(func() { w.Eval("window.plcOpenRequest&&window.plcOpenRequest(" + string(js) + ")") })
	})

	w.Navigate("http://" + ln.Addr().String() + "/")
	w.Run()
}
