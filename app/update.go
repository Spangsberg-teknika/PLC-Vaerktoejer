package main

// Opdatering: nyeste release på GitHub (Spangsberg-teknika/PLC-Vaerktoejer) med OneDrive-
// gruppemappen "Studiegruppe - Gruppe 1\M5\PLC\PLC Værktøjer" som backup. Den højeste version vinder.
// GOD-versionen (din egen hovedversion i \Teknika\M5\Proces\) opdateres aldrig herfra.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const AppVersion = "3.2"
const appName = "PLC Værktøjer"

type verInfo struct {
	App     string   `json:"app"`
	Version string   `json:"version"`
	Date    string   `json:"date"`
	Exe     string   `json:"exe"`
	Sha256  string   `json:"sha256"`
	Notes   []string `json:"notes"`
}

type checkResult struct {
	Version    string   `json:"version"`
	Available  bool     `json:"available"`
	Latest     string   `json:"latest,omitempty"`
	Date       string   `json:"date,omitempty"`
	Notes      []string `json:"notes,omitempty"`
	God        bool     `json:"god"`
	Found      bool     `json:"found"`
	FromSource bool     `json:"fromSource"`
}

var (
	exeOverride string // bruges af tests
	appDataDir  string // %APPDATA%\PLC-Vaerktoejer (sættes i main)
	startAndExit = func(exe string) {
		_ = exec.Command(exe, "--opdateret").Start()
		os.Exit(0)
	}
)

func exePath() string {
	if exeOverride != "" {
		return exeOverride
	}
	p, err := os.Executable()
	if err != nil {
		return ""
	}
	if q, err := filepath.EvalSymlinks(p); err == nil {
		p = q
	}
	return p
}

func isGod(exe string) bool {
	return strings.Contains(strings.ToLower(exe), strings.ToLower(`\Teknika\M5\Proces\`))
}

func sameDir(a, b string) bool {
	ca, _ := filepath.Abs(a)
	cb, _ := filepath.Abs(b)
	return strings.EqualFold(filepath.Clean(ca), filepath.Clean(cb))
}

// cmpVer: >0 hvis a er nyere end b
func cmpVer(a, b string) int {
	pa, pb := strings.Split(strings.TrimSpace(a), "."), strings.Split(strings.TrimSpace(b), ".")
	for i := 0; i < len(pa) || i < len(pb); i++ {
		var x, y int
		if i < len(pa) {
			x, _ = strconv.Atoi(pa[i])
		}
		if i < len(pb) {
			y, _ = strconv.Atoi(pb[i])
		}
		if x != y {
			if x > y {
				return 1
			}
			return -1
		}
	}
	return 0
}

var hexRe = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)

func checkJSON(b []byte) (*verInfo, error) {
	var v verInfo
	if err := json.Unmarshal(bytes.TrimPrefix(b, []byte("\xef\xbb\xbf")), &v); err != nil {
		return nil, errors.New("den valgte fil er ikke en gyldig version.json")
	}
	if v.App != appName || v.Version == "" || v.Exe == "" || filepath.Base(v.Exe) != v.Exe || !hexRe.MatchString(v.Sha256) {
		return nil, errors.New("den valgte fil er ikke en gyldig version.json")
	}
	return &v, nil
}

func readVersion(dir string) (*verInfo, error) {
	b, err := os.ReadFile(filepath.Join(dir, "version.json"))
	if err != nil {
		return nil, err
	}
	return checkJSON(b)
}

func manualFile() string { return filepath.Join(appDataDir, "opdateringsmappe.txt") }

// Mulige gruppemapper – den manuelt valgte først.
func candidateDirs() []string {
	var out []string
	seen := map[string]bool{}
	add := func(p string) {
		k := strings.ToLower(filepath.Clean(p))
		if p == "" || seen[k] {
			return
		}
		seen[k] = true
		out = append(out, p)
	}
	if appDataDir != "" {
		if b, err := os.ReadFile(manualFile()); err == nil {
			add(strings.TrimSpace(string(b)))
		}
	}
	var roots []string
	for _, e := range []string{"OneDriveCommercial", "OneDrive"} {
		if v := os.Getenv(e); v != "" {
			roots = append(roots, v)
		}
	}
	if up := os.Getenv("USERPROFILE"); up != "" {
		roots = append(roots, filepath.Join(up, "OneDrive - EFIF"))
		if m, _ := filepath.Glob(filepath.Join(up, "OneDrive*")); m != nil {
			roots = append(roots, m...)
		}
		roots = append(roots, up)
	}
	for _, r := range roots {
		for _, pat := range []string{
			filepath.Join(r, "Studiegruppe - Gruppe 1*", "M5", "PLC", appName),
			filepath.Join(r, "*", "Studiegruppe - Gruppe 1*", "M5", "PLC", appName),
			filepath.Join(r, appName),
		} {
			m, _ := filepath.Glob(pat)
			for _, d := range m {
				add(d)
			}
		}
	}
	return out
}

// GitHub: "latest/download" peger altid på nyeste release; exe'en hentes fra den præcise version (tag v<version>).
var ghRepo = "https://github.com/Spangsberg-teknika/PLC-Vaerktoejer"

const webDir = "web" // markerer, at opdateringen kommer fra GitHub

var httpGet = func(url string, max int64, timeout time.Duration) ([]byte, error) {
	c := &http.Client{Timeout: timeout}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "PLC-Vaerktoejer/"+AppVersion)
	res, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("svar %d", res.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, max+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > max {
		return nil, errors.New("for stor fil")
	}
	return b, nil
}

func webVersion() *verInfo {
	b, err := httpGet(ghRepo+"/releases/latest/download/version.json", 1<<20, 7*time.Second)
	if err != nil {
		return nil
	}
	v, err := checkJSON(b)
	if err != nil {
		return nil
	}
	return v
}

func localVersion() (*verInfo, string) {
	for _, d := range candidateDirs() {
		if v, err := readVersion(d); err == nil {
			return v, d
		}
	}
	return nil, ""
}

// findUpdate: den højeste version af GitHub og OneDrive (ved lige: GitHub).
func findUpdate() (*verInfo, string) {
	w := webVersion()
	l, d := localVersion()
	switch {
	case w == nil && l == nil:
		return nil, ""
	case w == nil:
		return l, d
	case l == nil || cmpVer(w.Version, l.Version) >= 0:
		return w, webDir
	default:
		return l, d
	}
}

func resultFor(v *verInfo, dir string) checkResult {
	exe := exePath()
	r := checkResult{Version: AppVersion, God: isGod(exe)}
	if v != nil {
		r.Found = true
		r.Latest, r.Date, r.Notes = v.Version, v.Date, v.Notes
		r.FromSource = dir != webDir && sameDir(filepath.Dir(exe), dir)
		r.Available = !r.God && !r.FromSource && cmpVer(v.Version, AppVersion) > 0
	}
	return r
}

func checkUpdate() string {
	v, d := findUpdate()
	b, _ := json.Marshal(resultFor(v, d))
	return string(b)
}

// Brugeren har selv peget på version.json
func useVersionFile(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	v, err := checkJSON(b)
	if err != nil {
		return "", err
	}
	dir := filepath.Dir(path)
	if appDataDir != "" {
		_ = os.MkdirAll(appDataDir, 0o755)
		_ = os.WriteFile(manualFile(), []byte(dir), 0o644)
	}
	out, _ := json.Marshal(resultFor(v, dir))
	return string(out), nil
}

func oldPath(exe string) string { return strings.TrimSuffix(exe, filepath.Ext(exe)) + ".old.exe" }
func newPath(exe string) string { return strings.TrimSuffix(exe, filepath.Ext(exe)) + ".new.exe" }

func applyUpdate() error {
	exe := exePath()
	if isGod(exe) {
		return errors.New("det her er din egen hovedversion – den opdateres ikke herfra")
	}
	v, dir := findUpdate()
	if v == nil {
		return errors.New("den nye version blev ikke fundet – tjek internetforbindelsen og prøv igen")
	}
	var data []byte
	var err error
	fail := "den nye version kunne ikke hentes – OneDrive er måske ikke færdig med at hente den. Vent lidt og prøv igen"
	if dir == webDir {
		fail = "den nye version kunne ikke hentes fra GitHub – tjek internetforbindelsen og prøv igen"
		data, err = httpGet(ghRepo+"/releases/download/v"+v.Version+"/"+v.Exe, 64<<20, 3*time.Minute)
	} else {
		data, err = os.ReadFile(filepath.Join(dir, v.Exe))
	}
	if err != nil || len(data) < 1<<20 || !bytes.HasPrefix(data, []byte("MZ")) {
		return errors.New(fail)
	}
	sum := sha256.Sum256(data)
	if !strings.EqualFold(hex.EncodeToString(sum[:]), v.Sha256) {
		return errors.New(fail)
	}
	nw, old := newPath(exe), oldPath(exe)
	if err := os.WriteFile(nw, data, 0o755); err != nil {
		return errors.New("programmets mappe er skrivebeskyttet – flyt PLC Værktøjer.exe til fx Skrivebordet og prøv igen")
	}
	_ = os.Remove(old)
	if err := os.Rename(exe, old); err != nil {
		_ = os.Remove(nw)
		return errors.New("kunne ikke gøre plads til den nye version: " + err.Error())
	}
	if err := os.Rename(nw, exe); err != nil {
		_ = os.Rename(old, exe)
		_ = os.Remove(nw)
		return errors.New("kunne ikke gøre plads til den nye version: " + err.Error())
	}
	go func() { time.Sleep(800 * time.Millisecond); startAndExit(exe) }() // lad svaret nå frem til siden først
	return nil
}

// Efter en opdatering: slet den gamle exe, når den forrige proces er lukket.
func cleanupOld() {
	old := oldPath(exePath())
	go func() {
		for i := 0; i < 30; i++ {
			if _, err := os.Stat(old); os.IsNotExist(err) {
				return
			}
			if os.Remove(old) == nil {
				return
			}
			time.Sleep(time.Second)
		}
	}()
}
