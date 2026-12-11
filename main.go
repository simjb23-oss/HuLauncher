package main

// 휴런처: Alt+Space 로 부르는 검색·도구 모음. 화면은 Edge 앱 창(ui.html), 일은 이 exe 가 127.0.0.1 에서 한다.
import (
	"crypto/rand"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

//go:embed ui.html
var uiHTML []byte

//go:embed pdf-lib.min.js
var pdfLib []byte

//go:embed icon.svg
var iconSVG []byte

var (
	user32  = syscall.NewLazyDLL("user32.dll")
	kernel  = syscall.NewLazyDLL("kernel32.dll")
	dataDir = filepath.Join(os.Getenv("LOCALAPPDATA"), "HuLauncher")
	appURL  string
	winMu   sync.Mutex
	winCmd  *exec.Cmd
)

func hide(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}

func msgBox(t, m string) {
	a, _ := syscall.UTF16PtrFromString(T(t))
	b, _ := syscall.UTF16PtrFromString(T(m))
	user32.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(b)), uintptr(unsafe.Pointer(a)), 0x40)
}

// ── 데이터 파일(노트·클립 기록) ──
func load(name string, v any) {
	if b, err := os.ReadFile(filepath.Join(dataDir, name)); err == nil {
		json.Unmarshal(b, v)
	}
}

func save(name string, v any) {
	os.MkdirAll(dataDir, 0o755)
	b, _ := json.Marshal(v)
	tmp := filepath.Join(dataDir, name+".tmp")
	if os.WriteFile(tmp, b, 0o600) == nil {
		os.Rename(tmp, filepath.Join(dataDir, name))
	}
}

var autostartExe string

func main() {
	if selfInstall() {
		return
	}
	// 이미 켜져 있으면 그 창만 앞으로
	mx, _ := syscall.UTF16PtrFromString("HuLauncher.Single")
	_, _, e := kernel.NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(mx)))
	if e == syscall.Errno(183) {
		// 다른 휴런처가 켜져 있으면(새로 받은 exe 일 수 있다) 옛 것을 끄고 넘겨받는다
		k := exec.Command("taskkill", "/F", "/FI", fmt.Sprintf("PID ne %d", os.Getpid()), "/IM", "HuLauncher.exe")
		hide(k)
		k.Run()
		go killOldWindow()
		time.Sleep(300 * time.Millisecond)
	}
	os.MkdirAll(dataDir, 0o755)
	tb := make([]byte, 16)
	rand.Read(tb)
	tok := hex.EncodeToString(tb)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		msgBox("휴런처", err.Error())
		return
	}
	mux := http.NewServeMux()
	routes(mux, tok)
	go http.Serve(ln, mux)
	appURL = fmt.Sprintf("http://%s/?t=%s", ln.Addr(), tok)
	go startIndex()
	go clipWatch()
	if os.Getenv("HUL_NOWINDOW") == "" {
		go trayLoop()
		go updateLoop()
	}
	if os.Getenv("HUL_NOWINDOW") != "" {
		fmt.Println(appURL)
	} else {
		// 1.7.7: 자동 업데이트는 설치 프로그램이 옛 휴런처를 먼저 꺼서(뮤텍스가 없어) 위에서 옛 창을 못 닫는다.
		// 옛 창은 죽은 주소를 붙잡고 「최신판 확인 중…」에서 멈추므로, 켤 때마다 남은 휴런처 창을 닫는다
		killOldWindow()
		if !hasArg("--hidden") {
			showWindow()
		}
	}
	hotkeyLoop() // 끝내기 전까지 여기서 돈다
}

func hasArg(a string) bool {
	for _, x := range os.Args[1:] {
		if x == a {
			return true
		}
	}
	return false
}

// ── 창 ──
func focusWindow() bool {
	// 내가 띄운 창(엣지 앱 창)이 살아 있을 때만. 같은 제목의 남의 창은 건드리지 않는다
	if winCmd == nil || winCmd.ProcessState != nil {
		return false
	}
	for _, name := range []string{"휴런처", "HuLauncher", "休启动器"} {
		t, _ := syscall.UTF16PtrFromString(name)
		h, _, _ := user32.NewProc("FindWindowW").Call(0, uintptr(unsafe.Pointer(t)))
		if h == 0 {
			continue
		}
		if v, _, _ := user32.NewProc("IsWindowVisible").Call(h); v == 0 {
			continue
		}
		user32.NewProc("ShowWindow").Call(h, 9) // SW_RESTORE
		user32.NewProc("SetForegroundWindow").Call(h)
		return true
	}
	return false
}

func showWindow() {
	if focusWindow() {
		return
	}
	winMu.Lock()
	defer winMu.Unlock()
	for _, e := range []string{
		filepath.Join(os.Getenv("ProgramFiles(x86)"), `Microsoft\Edge\Application\msedge.exe`),
		filepath.Join(os.Getenv("ProgramFiles"), `Microsoft\Edge\Application\msedge.exe`),
		filepath.Join(os.Getenv("ProgramFiles"), `Google\Chrome\Application\chrome.exe`),
	} {
		if _, err := os.Stat(e); err == nil {
			c := exec.Command(e, "--app="+appURL, "--user-data-dir="+filepath.Join(dataDir, "view"), "--window-size=1100,740", "--no-first-run", "--disable-features=Translate")
			if c.Start() == nil {
				winCmd = c
				go func() {
					c.Wait()
					winMu.Lock()
					if winCmd == c {
						winCmd = nil
					}
					winMu.Unlock()
				}()
				return
			}
		}
	}
	exec.Command("rundll32", "url.dll,FileProtocolHandler", appURL).Start()
}

// Alt+Space 전역 단축키. 다른 프로그램이 이미 쓰면 Ctrl+Alt+Space 로 바꾼다.
var hotkeyName = "Alt+Space"

func hotkeyLoop() {
	runtime.LockOSThread()
	reg := user32.NewProc("RegisterHotKey")
	ok := false
	for i := 0; i < 10 && !ok; i++ { // 옛 휴런처가 막 꺼지는 중이면 잠깐 기다렸다 다시
		r, _, _ := reg.Call(0, 1, 0x0001|0x4000, 0x20)
		ok = r != 0
		if !ok {
			time.Sleep(300 * time.Millisecond)
		}
	}
	if !ok { // MOD_ALT|MOD_NOREPEAT, VK_SPACE
		hotkeyName = "Ctrl+Alt+Space"
		reg.Call(0, 1, 0x0001|0x0002|0x4000, 0x20)
	}
	type msg struct {
		hwnd    uintptr
		message uint32
		wParam  uintptr
		lParam  uintptr
		time    uint32
		pt      [2]int32
	}
	var m msg
	get := user32.NewProc("GetMessageW")
	for {
		r, _, _ := get.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			return
		}
		if m.message == 0x0312 { // WM_HOTKEY
			go showWindow()
		}
	}
}

// ── API ──
func routes(mux *http.ServeMux, tok string) {
	js := func(w http.ResponseWriter, v any) { json.NewEncoder(w).Encode(v) }
	body := func(r *http.Request, v any) { json.NewDecoder(r.Body).Decode(v) }
	api := func(p string, h http.HandlerFunc) {
		mux.HandleFunc(p, func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-T") != tok && r.URL.Query().Get("t") != tok {
				http.Error(w, "forbidden", 403)
				return
			}
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			h(w, r)
		})
	}
	routes2(mux, api)
	routes3(mux, api)
	routesStore(api)
	routesClaude(api)
	routesSettings(api)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" || r.URL.Query().Get("t") != tok {
			http.Error(w, "forbidden", 403)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(uiHTML)
	})
	mux.HandleFunc("/icon.svg", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/svg+xml")
		w.Write(iconSVG)
	})
	api("/pdf-lib.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write(pdfLib)
	})
	api("/api/init", func(w http.ResponseWriter, r *http.Request) {
		home, _ := os.UserHomeDir()
		js(w, map[string]any{"hotkey": hotkeyName, "home": home, "indexed": indexCount(), "autostart": autostartOn(), "capdir": capDir()})
	})
	api("/api/search", func(w http.ResponseWriter, r *http.Request) {
		js(w, searchFiles(r.URL.Query().Get("q"), 60))
	})
	api("/api/open", func(w http.ResponseWriter, r *http.Request) {
		var a struct{ Path, How string }
		body(r, &a)
		if a.How == "folder" {
			exec.Command("explorer.exe", "/select,", a.Path).Start()
		} else {
			exec.Command("rundll32", "url.dll,FileProtocolHandler", a.Path).Start()
		}
		js(w, "ok")
	})
	api("/api/pick", func(w http.ResponseWriter, r *http.Request) {
		js(w, pick(r.URL.Query().Get("mode")))
	})
	// 휴클립
	api("/api/clips", func(w http.ResponseWriter, r *http.Request) {
		clipMu.Lock()
		defer clipMu.Unlock()
		js(w, clips)
	})
	api("/api/clip-set", func(w http.ResponseWriter, r *http.Request) {
		var a struct {
			Text  string
			Pin   *bool
			ID    int64
			Del   bool
			Clear bool
		}
		body(r, &a)
		clipMu.Lock()
		switch {
		case a.Clear:
			keep := []Clip{}
			for _, c := range clips {
				if c.Pin {
					keep = append(keep, c)
				}
			}
			clips = keep
		case a.Del:
			for i, c := range clips {
				if c.ID == a.ID {
					clips = append(clips[:i], clips[i+1:]...)
					break
				}
			}
		case a.Pin != nil:
			for i := range clips {
				if clips[i].ID == a.ID {
					clips[i].Pin = *a.Pin
				}
			}
		}
		save("clips.json", clips)
		clipMu.Unlock()
		if a.Text != "" {
			setClipboard(a.Text)
		}
		js(w, "ok")
	})
	// 휴노트
	api("/api/notes", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			var v json.RawMessage
			body(r, &v)
			if len(v) > 0 {
				os.WriteFile(filepath.Join(dataDir, "notes.json"), v, 0o600)
			}
			js(w, "ok")
			return
		}
		b, err := os.ReadFile(filepath.Join(dataDir, "notes.json"))
		if err != nil {
			b = []byte("[]")
		}
		w.Write(b)
	})
	// 휴캡처
	api("/api/capture", func(w http.ResponseWriter, r *http.Request) {
		var a struct {
			Mode  string
			Delay int
		}
		body(r, &a)
		p, err := capture(a.Mode, a.Delay)
		js(w, map[string]any{"path": p, "err": errS(err)})
	})
	api("/api/captures", func(w http.ResponseWriter, r *http.Request) {
		js(w, listCaptures())
	})
	api("/api/copyimg", func(w http.ResponseWriter, r *http.Request) {
		var a struct{ Path string }
		body(r, &a)
		js(w, map[string]any{"err": errS(copyImage(a.Path))})
	})
	// 그림 읽기(미리보기 · 사진 줄이기)
	api("/api/file", func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Query().Get("p")
		ct := map[string]string{".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".gif": "image/gif", ".webp": "image/webp", ".bmp": "image/bmp", ".pdf": "application/pdf"}[strings.ToLower(filepath.Ext(p))]
		if ct == "" {
			http.Error(w, "그림 · PDF 만", 400)
			return
		}
		f, err := os.Open(p)
		if err != nil {
			http.Error(w, err.Error(), 404)
			return
		}
		defer f.Close()
		fi, _ := f.Stat()
		w.Header().Set("Content-Type", ct)
		http.ServeContent(w, r, "", fi.ModTime(), f)
	})
	api("/api/write", func(w http.ResponseWriter, r *http.Request) {
		var a struct{ Path, Data string }
		body(r, &a)
		i := strings.Index(a.Data, ",")
		b, err := base64.StdEncoding.DecodeString(a.Data[i+1:])
		if err == nil {
			a.Path = freeName(a.Path)
			err = os.WriteFile(a.Path, b, 0o644)
		}
		js(w, map[string]any{"path": a.Path, "size": len(b), "err": errS(err)})
	})
	// 휴이름
	api("/api/rename", func(w http.ResponseWriter, r *http.Request) {
		var a struct{ Pairs [][2]string }
		body(r, &a)
		js(w, renameAll(a.Pairs))
	})
	// 휴용량
	api("/api/du", func(w http.ResponseWriter, r *http.Request) {
		js(w, du(r.URL.Query().Get("p")))
	})
	api("/api/autostart", func(w http.ResponseWriter, r *http.Request) {
		var a struct{ On bool }
		body(r, &a)
		js(w, map[string]any{"err": errS(setAutostart(a.On))})
	})
	api("/api/quit", func(w http.ResponseWriter, r *http.Request) {
		js(w, "ok")
		go func() {
			time.Sleep(300 * time.Millisecond)
			winMu.Lock()
			if winCmd != nil && winCmd.Process != nil {
				winCmd.Process.Kill()
			}
			winMu.Unlock()
			os.Exit(0)
		}()
	})
}

func errS(e error) string {
	if e == nil {
		return ""
	}
	return e.Error()
}

func freeName(p string) string {
	if _, err := os.Stat(p); err != nil {
		return p
	}
	ext := filepath.Ext(p)
	base := strings.TrimSuffix(p, ext)
	for i := 2; ; i++ {
		q := fmt.Sprintf("%s (%d)%s", base, i, ext)
		if _, err := os.Stat(q); err != nil {
			return q
		}
	}
}

// ── 휴이름: 서로 이름을 맞바꾸는 경우도 되게 임시 이름을 거친다 ──
func renameAll(pairs [][2]string) map[string]any {
	type step struct{ from, tmp, to string }
	var steps []step
	newSet, oldSet := map[string]bool{}, map[string]bool{}
	for _, p := range pairs {
		oldSet[strings.ToLower(p[0])] = true
	}
	for _, p := range pairs {
		if p[0] == p[1] || strings.TrimSpace(filepath.Base(p[1])) == "" {
			continue
		}
		low := strings.ToLower(p[1])
		if newSet[low] {
			return map[string]any{"err": "새 이름이 겹칩니다: " + filepath.Base(p[1])}
		}
		newSet[low] = true
		if _, err := os.Stat(p[1]); err == nil && !oldSet[low] {
			return map[string]any{"err": "이미 있는 이름입니다: " + filepath.Base(p[1])}
		}
		steps = append(steps, step{p[0], p[0] + ".hul-tmp", p[1]})
	}
	for i, s := range steps {
		if err := os.Rename(s.from, s.tmp); err != nil {
			for _, b := range steps[:i] {
				os.Rename(b.tmp, b.from)
			}
			return map[string]any{"err": err.Error(), "done": 0}
		}
	}
	done := 0
	for _, s := range steps {
		if err := os.Rename(s.tmp, s.to); err != nil {
			os.Rename(s.tmp, s.from)
			continue
		}
		done++
	}
	return map[string]any{"done": done}
}

// ── 휴용량 ──
type DU struct {
	Name  string `json:"name"`
	Path  string `json:"path"`
	Size  int64  `json:"size"`
	Files int    `json:"files"`
	Dir   bool   `json:"dir"`
}

func du(p string) []DU {
	ents, err := os.ReadDir(p)
	if err != nil {
		return []DU{}
	}
	out := make([]DU, len(ents))
	var wg sync.WaitGroup
	sem := make(chan struct{}, runtime.NumCPU())
	for i, e := range ents {
		out[i] = DU{Name: e.Name(), Path: filepath.Join(p, e.Name()), Dir: e.IsDir()}
		if !e.IsDir() {
			if fi, err := e.Info(); err == nil {
				out[i].Size, out[i].Files = fi.Size(), 1
			}
			continue
		}
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			filepath.WalkDir(out[i].Path, func(_ string, d os.DirEntry, err error) error {
				if err == nil && !d.IsDir() {
					if fi, err := d.Info(); err == nil {
						out[i].Size += fi.Size()
						out[i].Files++
					}
				}
				return nil
			})
		}(i)
	}
	wg.Wait()
	sort.Slice(out, func(a, b int) bool { return out[a].Size > out[b].Size })
	return out
}

// ── 파일 고르기 ──
func pick(mode string) []string {
	var ps string
	switch mode {
	case "folder":
		ps = `Add-Type -AssemblyName System.Windows.Forms;$d=New-Object System.Windows.Forms.FolderBrowserDialog;if($d.ShowDialog((New-Object System.Windows.Forms.Form -Property @{TopMost=$true}))-eq'OK'){$d.SelectedPath}`
	case "pdf":
		ps = `Add-Type -AssemblyName System.Windows.Forms;$d=New-Object System.Windows.Forms.OpenFileDialog;$d.Multiselect=$true;$d.Filter='PDF|*.pdf';if($d.ShowDialog((New-Object System.Windows.Forms.Form -Property @{TopMost=$true}))-eq'OK'){$d.FileNames}`
	case "image":
		ps = `Add-Type -AssemblyName System.Windows.Forms;$d=New-Object System.Windows.Forms.OpenFileDialog;$d.Multiselect=$true;$d.Filter='그림|*.jpg;*.jpeg;*.png;*.webp;*.bmp;*.gif';if($d.ShowDialog((New-Object System.Windows.Forms.Form -Property @{TopMost=$true}))-eq'OK'){$d.FileNames}`
	default:
		ps = `Add-Type -AssemblyName System.Windows.Forms;$d=New-Object System.Windows.Forms.OpenFileDialog;$d.Multiselect=$true;$d.Filter='모든 파일|*.*';if($d.ShowDialog((New-Object System.Windows.Forms.Form -Property @{TopMost=$true}))-eq'OK'){$d.FileNames}`
	}
	out := []string{}
	for _, l := range psLines(ps) {
		out = append(out, l)
	}
	return out
}

func psLines(ps string) []string {
	c := exec.Command("powershell.exe", "-NoProfile", "-STA", "-Command", "[Console]::OutputEncoding=[Text.Encoding]::UTF8;"+ps)
	hide(c)
	b, _ := c.Output()
	var out []string
	for _, l := range strings.Split(strings.ReplaceAll(string(b), "\r", ""), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

// ── 윈도우 시작 때 켜기(HKCU Run) ──
func autostartOn() bool {
	c := exec.Command("reg.exe", "query", `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, "/v", "HuLauncher")
	hide(c)
	return c.Run() == nil
}

func setAutostart(on bool) error {
	var c *exec.Cmd
	if on {
		exe, _ := os.Executable()
		if autostartExe != "" {
			exe = autostartExe
		}
		c = exec.Command("reg.exe", "add", `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, "/v", "HuLauncher", "/d", `"`+exe+`" --hidden`, "/f")
	} else {
		c = exec.Command("reg.exe", "delete", `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, "/v", "HuLauncher", "/f")
	}
	hide(c)
	if b, err := c.CombinedOutput(); err != nil {
		return fmt.Errorf("%s", strings.TrimSpace(string(b)))
	}
	return nil
}

// 옛 휴런처가 띄운 Edge 앱 창(같은 프로필 폴더)을 닫는다
func killOldWindow() {
	k := exec.Command("powershell.exe", "-NoProfile", "-Command", "Get-CimInstance Win32_Process -Filter \"name='msedge.exe' or name='chrome.exe'\" | ?{$_.CommandLine -like '*HuLauncher\\view*'} | %{Stop-Process -Id $_.ProcessId -Force -EA 0}")
	hide(k)
	k.Run()
}
