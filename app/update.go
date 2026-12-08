package main

// Opdatering fra GitHub: grenen "dist" i Spangsberg-teknika/PLC-Vaerktoejer indeholder altid
// den nyeste version.json + exe. GOD-versionen (der ligger en GOD.txt ved siden af exe'en)
// opdateres aldrig herfra.
//
// Tjek og hentning kører i baggrunden. Vinduet spørger selv efter svaret (poll), så intet
// skal "skubbes" ind i vinduet fra en baggrundstråd.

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
	"sync"
	"time"
)

const AppVersion = "3.6.1"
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
	Version   string   `json:"version"`
	Available bool     `json:"available"`
	Latest    string   `json:"latest,omitempty"`
	Date      string   `json:"date,omitempty"`
	Notes     []string `json:"notes,omitempty"`
	God       bool     `json:"god"`
	Found     bool     `json:"found"`
}

var (
	exeOverride  string // bruges af tests
	appDataDir   string // %APPDATA%\PLC-Vaerktoejer (sættes i main)
	ghBase       = "https://raw.githubusercontent.com/Spangsberg-teknika/PLC-Vaerktoejer/dist/"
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

// GOD = der ligger en GOD.txt i samme mappe som exe'en.
func isGod(exe string) bool {
	if exe == "" {
		return false
	}
	_, err := os.Stat(filepath.Join(filepath.Dir(exe), "GOD.txt"))
	return err == nil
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
		return nil, errors.New("ugyldig version.json")
	}
	if v.App != appName || v.Version == "" || v.Exe == "" || filepath.Base(v.Exe) != v.Exe || !hexRe.MatchString(v.Sha256) {
		return nil, errors.New("ugyldig version.json")
	}
	return &v, nil
}

var httpGet = func(url string, max int64, timeout time.Duration) ([]byte, error) {
	c := &http.Client{Timeout: timeout}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "PLC-Vaerktoejer/"+AppVersion)
	req.Header.Set("Cache-Control", "no-cache")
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
	b, err := httpGet(ghBase+"version.json", 1<<20, 8*time.Second)
	if err != nil {
		return nil
	}
	v, err := checkJSON(b)
	if err != nil {
		return nil
	}
	return v
}

func checkUpdate() string {
	r := checkResult{Version: AppVersion, God: isGod(exePath())}
	if v := webVersion(); v != nil {
		r.Found = true
		r.Latest, r.Date, r.Notes = v.Version, v.Date, v.Notes
		r.Available = !r.God && cmpVer(v.Version, AppVersion) > 0
	}
	b, _ := json.Marshal(r)
	return string(b)
}

func oldPath(exe string) string { return strings.TrimSuffix(exe, filepath.Ext(exe)) + ".old.exe" }
func newPath(exe string) string { return strings.TrimSuffix(exe, filepath.Ext(exe)) + ".new.exe" }

// applyUpdate henter den nye exe og bytter den ind. Ved succes genstartes programmet lidt efter.
func applyUpdate() error {
	exe := exePath()
	if isGod(exe) {
		return errors.New("det her er din egen hovedversion – den opdateres ikke herfra")
	}
	v := webVersion()
	if v == nil {
		return errors.New("GitHub kunne ikke nås – tjek internetforbindelsen og prøv igen")
	}
	fail := errors.New("den nye version kunne ikke hentes fra GitHub – prøv igen om lidt")
	data, err := httpGet(ghBase+v.Exe, 64<<20, 3*time.Minute)
	if err != nil || len(data) < 1<<20 || !bytes.HasPrefix(data, []byte("MZ")) {
		return fail
	}
	sum := sha256.Sum256(data)
	if !strings.EqualFold(hex.EncodeToString(sum[:]), v.Sha256) {
		return fail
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
	go func() { time.Sleep(1500 * time.Millisecond); startAndExit(exe) }() // så vinduet når at vise "starter nu"
	return nil
}

// ---- baggrundsjob, som vinduet spørger efter (poll) ----

type job struct {
	mu      sync.Mutex
	running bool
	result  string
}

// start: starter fn i baggrunden, hvis den ikke allerede kører.
func (j *job) start(fn func() string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.running {
		return
	}
	j.running, j.result = true, ""
	go func() {
		r := fn()
		j.mu.Lock()
		j.running, j.result = false, r
		j.mu.Unlock()
	}()
}

// poll: "" mens jobbet kører, ellers resultatet (som så nulstilles).
func (j *job) poll() string {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.running {
		return ""
	}
	r := j.result
	j.result = ""
	return r
}

var checkJob, applyJob job

func applyResult() string {
	if err := applyUpdate(); err != nil {
		return "err:" + err.Error()
	}
	return "ok"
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
