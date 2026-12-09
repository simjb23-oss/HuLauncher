package main

// 휴찾기(파일 색인) · 휴클립(클립보드 기록) · 휴캡처(화면 찍기)
import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

// ── 휴찾기: 내 폴더(문서·바탕화면·다운로드·OneDrive 등)를 메모리에 색인해 이름으로 바로 찾는다 ──
type Hit struct {
	Name string `json:"name"`
	Path string `json:"path"`
	Dir  bool   `json:"dir"`
	Size int64  `json:"size"`
	Mod  int64  `json:"mod"`
}

var (
	idxMu sync.RWMutex
	idx   []Hit
	idxLo []string
)

var skipDirs = map[string]bool{"node_modules": true, ".git": true, "appdata": true, "$recycle.bin": true, "__pycache__": true, ".venv": true, "venv": true, "obj": true, ".cache": true, ".gradle": true, ".nuget": true}

func startIndex() {
	for {
		buildIndex()
		time.Sleep(10 * time.Minute)
	}
}

func buildIndex() {
	home, _ := os.UserHomeDir()
	var hits []Hit
	var los []string
	filepath.WalkDir(home, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			if d != nil && d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		n := d.Name()
		if d.IsDir() && p != home && (skipDirs[strings.ToLower(n)] || strings.HasPrefix(n, ".")) {
			return filepath.SkipDir
		}
		if p == home {
			return nil
		}
		h := Hit{Name: n, Path: p, Dir: d.IsDir()}
		if fi, err := d.Info(); err == nil {
			h.Size, h.Mod = fi.Size(), fi.ModTime().Unix()
		}
		hits = append(hits, h)
		los = append(los, strings.ToLower(n))
		return nil
	})
	idxMu.Lock()
	idx, idxLo = hits, los
	idxMu.Unlock()
}

func indexCount() int {
	idxMu.RLock()
	defer idxMu.RUnlock()
	return len(idx)
}

// 띄어쓴 낱말이 모두 이름에 들어 있으면 맞음. 앞부분이 맞을수록 · 최근일수록 위로.
func searchFiles(q string, limit int) []Hit {
	words := strings.Fields(strings.ToLower(q))
	out := []Hit{}
	if len(words) == 0 {
		return out
	}
	type sc struct {
		h Hit
		s int64
	}
	var res []sc
	idxMu.RLock()
	for i, lo := range idxLo {
		ok := true
		for _, w := range words {
			if !strings.Contains(lo, w) {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}
		s := idx[i].Mod / 86400
		if strings.HasPrefix(lo, words[0]) {
			s += 100000
		}
		if lo == strings.Join(words, " ") {
			s += 200000
		}
		res = append(res, sc{idx[i], s})
	}
	idxMu.RUnlock()
	sort.Slice(res, func(a, b int) bool { return res[a].s > res[b].s })
	for i := 0; i < len(res) && i < limit; i++ {
		out = append(out, res[i].h)
	}
	return out
}

// ── 휴클립 ──
type Clip struct {
	ID   int64  `json:"id"`
	Text string `json:"text"`
	At   int64  `json:"at"`
	Pin  bool   `json:"pin"`
}

var (
	clipMu   sync.Mutex
	clips    = []Clip{}
	lastSet  string
	clipKeep = 300
)

func clipWatch() {
	load("clips.json", &clips)
	seqP := user32.NewProc("GetClipboardSequenceNumber")
	var last uintptr
	for {
		time.Sleep(700 * time.Millisecond)
		s, _, _ := seqP.Call()
		if s == last {
			continue
		}
		last = s
		t, ok := getClipboard()
		if !ok || strings.TrimSpace(t) == "" || len(t) > 200000 {
			continue
		}
		clipMu.Lock()
		// 같은 글이 이미 있으면 맨 위로만 올린다
		pin := false
		for i, c := range clips {
			if c.Text == t {
				pin = c.Pin
				clips = append(clips[:i], clips[i+1:]...)
				break
			}
		}
		clips = append([]Clip{{ID: time.Now().UnixMilli(), Text: t, At: time.Now().Unix(), Pin: pin}}, clips...)
		if len(clips) > clipKeep {
			keep := clips[:0]
			for i, c := range clips {
				if c.Pin || i < clipKeep {
					keep = append(keep, c)
				}
			}
			clips = keep
		}
		save("clips.json", clips)
		clipMu.Unlock()
	}
}

func openClip() bool {
	for i := 0; i < 10; i++ {
		if r, _, _ := user32.NewProc("OpenClipboard").Call(0); r != 0 {
			return true
		}
		time.Sleep(30 * time.Millisecond)
	}
	return false
}

func getClipboard() (string, bool) {
	if !openClip() {
		return "", false
	}
	defer user32.NewProc("CloseClipboard").Call()
	h, _, _ := user32.NewProc("GetClipboardData").Call(13) // CF_UNICODETEXT
	if h == 0 {
		return "", false
	}
	p, _, _ := kernel.NewProc("GlobalLock").Call(h)
	if p == 0 {
		return "", false
	}
	defer kernel.NewProc("GlobalUnlock").Call(h)
	n, _, _ := kernel.NewProc("GlobalSize").Call(h)
	u := unsafe.Slice((*uint16)(unsafe.Pointer(p)), n/2)
	for i, c := range u {
		if c == 0 {
			u = u[:i]
			break
		}
	}
	return string(utf16.Decode(u)), true
}

func setClipboard(t string) {
	if !openClip() {
		return
	}
	defer user32.NewProc("CloseClipboard").Call()
	user32.NewProc("EmptyClipboard").Call()
	u := utf16.Encode([]rune(t + "\x00"))
	h, _, _ := kernel.NewProc("GlobalAlloc").Call(0x0002, uintptr(len(u)*2)) // GMEM_MOVEABLE
	p, _, _ := kernel.NewProc("GlobalLock").Call(h)
	copy(unsafe.Slice((*uint16)(unsafe.Pointer(p)), len(u)), u)
	kernel.NewProc("GlobalUnlock").Call(h)
	user32.NewProc("SetClipboardData").Call(13, h)
}

// ── 휴캡처: 전체 화면은 바로 찍고, 영역은 윈도우 캡처 도구를 불러 클립보드로 받은 뒤 파일로 남긴다 ──
func capDir() string {
	home, _ := os.UserHomeDir()
	d := filepath.Join(home, "Pictures", "휴캡처")
	os.MkdirAll(d, 0o755)
	return d
}

func capture(mode string, delay int) (string, error) {
	if delay > 0 && delay <= 10 {
		time.Sleep(time.Duration(delay) * time.Second)
	}
	out := filepath.Join(capDir(), "휴캡처 "+time.Now().Format("2006-01-02 150405")+".png")
	q := strings.ReplaceAll(out, "'", "''")
	var ps string
	switch mode {
	case "region":
		// 캡처 도구(영역 고르기)를 띄우고, 클립보드에 그림이 들어오면 저장
		ps = `Add-Type -AssemblyName System.Windows.Forms,System.Drawing;[System.Windows.Forms.Clipboard]::Clear();Start-Process 'ms-screenclip:';$t=0;while($t -lt 600){Start-Sleep -Milliseconds 200;$t++;$i=[System.Windows.Forms.Clipboard]::GetImage();if($i){$i.Save('` + q + `',[System.Drawing.Imaging.ImageFormat]::Png);'OK';break}}`
	default:
		ps = `Add-Type -AssemblyName System.Windows.Forms,System.Drawing;Add-Type -MemberDefinition '[DllImport("user32.dll")]public static extern bool SetProcessDPIAware();' -Name D -Namespace W;[W.D]::SetProcessDPIAware()|Out-Null;$b=[System.Windows.Forms.SystemInformation]::VirtualScreen;$m=New-Object System.Drawing.Bitmap $b.Width,$b.Height;$g=[System.Drawing.Graphics]::FromImage($m);$g.CopyFromScreen($b.Left,$b.Top,0,0,$m.Size);$m.Save('` + q + `',[System.Drawing.Imaging.ImageFormat]::Png);'OK'`
	}
	r := psLines(ps)
	if len(r) == 0 || r[len(r)-1] != "OK" {
		if mode == "region" {
			return "", fmt.Errorf("영역을 고르지 않았거나 2분이 지났습니다")
		}
		return "", fmt.Errorf("화면을 찍지 못했습니다")
	}
	if mode != "region" {
		copyImage(out)
	}
	return out, nil
}

func copyImage(p string) error {
	q := strings.ReplaceAll(p, "'", "''")
	r := psLines(`Add-Type -AssemblyName System.Windows.Forms,System.Drawing;$i=[System.Drawing.Image]::FromFile('` + q + `');[System.Windows.Forms.Clipboard]::SetImage($i);$i.Dispose();'OK'`)
	if len(r) == 0 || r[len(r)-1] != "OK" {
		return fmt.Errorf("클립보드에 넣지 못했습니다")
	}
	return nil
}

func listCaptures() []Hit {
	d := capDir()
	ents, _ := os.ReadDir(d)
	out := []Hit{}
	for _, e := range ents {
		if strings.HasSuffix(strings.ToLower(e.Name()), ".png") {
			fi, err := e.Info()
			if err == nil {
				out = append(out, Hit{Name: e.Name(), Path: filepath.Join(d, e.Name()), Size: fi.Size(), Mod: fi.ModTime().Unix()})
			}
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Mod > out[b].Mod })
	if len(out) > 60 {
		out = out[:60]
	}
	return out
}

var _ = syscall.Errno(0)
var _ = exec.Command
