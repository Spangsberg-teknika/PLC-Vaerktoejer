//go:build windows

package main

// Luk med X: Har projektet ikke-gemte ændringer, fanges WM_CLOSE, og vinduet spørger
// Gem / Gem ikke / Annuller (vinduet poller plcClosePoll). Er alt gemt, lukkes med det samme.

import (
	"sync"
	"syscall"
	"time"
)

var (
	procSetWindowLongPtr = user32.NewProc("SetWindowLongPtrW")
	procCallWindowProc   = user32.NewProc("CallWindowProcW")
	procPostMessage      = user32.NewProc("PostMessageW")
)

const (
	wmClose     = 0x0010
	gwlpWndProc = ^uintptr(3) // -4
)

var closeGuard struct {
	mu        sync.Mutex
	dirty     bool      // vinduet melder: der er ikke-gemte ændringer
	allow     bool      // vinduet har sagt OK til at lukke
	requested time.Time // tidspunkt for et X-klik, som vinduet endnu ikke har svaret på
	oldProc   uintptr
	hwnd      uintptr
}

var closeProc = syscall.NewCallback(func(hwnd, msg, wp, lp uintptr) uintptr {
	if msg == wmClose {
		g := &closeGuard
		g.mu.Lock()
		pass := g.allow || !g.dirty
		// Sikkerhed: svarer vinduet ikke (fx hvis siden er gået i stå), lukker et nyt X-klik efter 3 sek.
		if !pass && !g.requested.IsZero() && time.Since(g.requested) > 3*time.Second {
			pass = true
		}
		if !pass && g.requested.IsZero() {
			g.requested = time.Now()
		}
		g.mu.Unlock()
		if !pass {
			return 0
		}
	}
	r, _, _ := procCallWindowProc.Call(closeGuard.oldProc, hwnd, msg, wp, lp)
	return r
})

func installCloseGuard(hwnd uintptr) {
	closeGuard.hwnd = hwnd
	old, _, _ := procSetWindowLongPtr.Call(hwnd, gwlpWndProc, closeProc)
	closeGuard.oldProc = old
}

// plcSetDirty: vinduet melder, om der er ikke-gemte ændringer.
func setDirty(d bool) {
	closeGuard.mu.Lock()
	closeGuard.dirty = d
	closeGuard.mu.Unlock()
}

// plcClosePoll: "1" hvis brugeren har trykket X og vinduet skal spørge.
func closePoll() string {
	closeGuard.mu.Lock()
	defer closeGuard.mu.Unlock()
	if closeGuard.requested.IsZero() {
		return ""
	}
	closeGuard.requested = time.Time{}
	return "1"
}

// plcCloseNow: luk vinduet (efter Gem / Gem ikke).
func closeNow() {
	closeGuard.mu.Lock()
	closeGuard.allow = true
	closeGuard.mu.Unlock()
	procPostMessage.Call(closeGuard.hwnd, wmClose, 0, 0)
}
