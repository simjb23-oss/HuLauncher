package main

// 휴프로그램받기: GitHub 릴리스(simjb23-oss/…)에서 휴롬 사내 프로그램의 최신판을 받아 설치한다.

import (
	"encoding/json"
	"errors"
	"io"
	"net"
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

type storeApp struct {
	Repo string `json:"repo"`
	Name string `json:"name"`
	Desc string `json:"desc"`
	Exe  string `json:"exe"` // 설치된 뒤 이 이름의 exe 를 찾아 「설치됨」 표시
}

var storeApps = []storeApp{
	{"HuLauncher", "휴런처", "Alt+Space 업무 도구 모음 (이 프로그램)", "HuLauncher.exe"},
	{"HuView", "휴뷰", "사진 · 3D 도면 보기", "HuView.exe"},
	{"HuZip", "휴압축", "압축 · 풀기 (7z · zip · rar)", "HuZip.exe"},
	{"HuClean", "휴클린", "PC 정리 · 프로그램 제거 · 은행 보안 플러그인 지우기", "HuClean.exe"},
	{"HuSearch", "휴검색", "디스크 전체 파일 이름 바로 찾기 (인터넷 없이)", "HuSearch.exe"},
	{"HuHangul", "휴한글", "한글 hwp · hwpx 열기 · 글자 고치기", "HuHangul.exe"},
	{"HuPDF", "휴PDF", "PDF 합치기 · 나누기 · 글자 고치기 · 서명 · 도장", "HuPDF.exe"},
	{"HuPrinter", "휴프린터", "회사 프린터 한 번에 연결 · 네트워크 프린터 찾기", "HuPrinter.exe"},
	{"HuTIA", "휴티아", "3D 설계 · 곡면 · 도면 · 원액기 부품 (설치 파일이 커서 받는 데 몇 분 걸립니다)", "HuTIA.exe"},
}

const storeOwner = "simjb23-oss"

var storeHTTP = &http.Client{Timeout: 8 * time.Second}

type ghAsset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
	Size int64  `json:"size"`
}
type ghRelease struct {
	Tag    string    `json:"tag_name"`
	Name   string    `json:"name"`
	Body   string    `json:"body"`
	Assets []ghAsset `json:"assets"`
	Pub    string    `json:"published_at"`
}

// ── 받은 목록 저장(1.7.6) ──
// 로그인 없는 GitHub API 는 같은 바깥 주소에서 시간당 60번까지다. 회사 PC 들이 한 주소를 같이 쓰므로
// 받은 답을 %LOCALAPPDATA%\HuLauncher\store_cache.json 에 두고, 30분 안이면 다시 묻지 않는다.
// API 가 실패하면 지난번 목록을 쓰고, 그것도 없으면 한도를 안 쓰는 바로 받기 주소로 받는다.
type relCache struct {
	Saved int64     `json:"saved"`
	Soon  bool      `json:"soon,omitempty"`
	Rel   ghRelease `json:"rel"`
}

const relFresh = 30 * time.Minute

var (
	relMu  sync.Mutex
	relMem map[string]relCache
)

func relCachePath() string {
	return filepath.Join(os.Getenv("LOCALAPPDATA"), "HuLauncher", "store_cache.json")
}

func relLoad() {
	if relMem != nil {
		return
	}
	relMem = map[string]relCache{}
	if b, err := os.ReadFile(relCachePath()); err == nil {
		json.Unmarshal(b, &relMem)
	}
}

func relPut(repo string, c relCache) {
	relMu.Lock()
	defer relMu.Unlock()
	relLoad()
	relMem[repo] = c
	os.MkdirAll(filepath.Dir(relCachePath()), 0o755)
	if b, err := json.Marshal(relMem); err == nil {
		tmp := relCachePath() + ".tmp"
		if os.WriteFile(tmp, b, 0o644) == nil {
			os.Rename(tmp, relCachePath())
		}
	}
}

// 저장해 둔 답(나이와 상관없이)
func cachedRelease(repo string) (relCache, bool) {
	relMu.Lock()
	defer relMu.Unlock()
	relLoad()
	c, ok := relMem[repo]
	return c, ok
}

// 바로 받기 주소 — API 한도를 쓰지 않는다
func directAsset(repo string) *ghAsset {
	name := repo + "_Setup.exe"
	if c, ok := cachedRelease(repo); ok {
		if as := pickAsset(&c.Rel); as != nil {
			name = as.Name
		}
	}
	return &ghAsset{Name: name, URL: "https://github.com/" + storeOwner + "/" + repo + "/releases/latest/download/" + name}
}

// 실패한 까닭을 사람이 읽을 글로
func apiFail(res *http.Response, err error) error {
	if err != nil {
		var ne net.Error
		if errors.As(err, &ne) && ne.Timeout() {
			return errString("GitHub 에 닿지 못했습니다(8초 시간 초과 — 회사망에서 막혔을 수 있음)")
		}
		return errString("GitHub 에 닿지 못했습니다(인터넷 · 회사망 막힘)")
	}
	if (res.StatusCode == 403 || res.StatusCode == 429) && res.Header.Get("X-RateLimit-Remaining") == "0" {
		msg := "GitHub 확인 한도(시간당 60번, 회사가 같이 씀)를 다 썼습니다"
		if t, e := strconv.ParseInt(res.Header.Get("X-RateLimit-Reset"), 10, 64); e == nil {
			msg += " — " + time.Unix(t, 0).Format("15:04") + " 에 풀립니다"
		}
		return errString(msg)
	}
	if res.StatusCode == 403 || res.StatusCode == 407 || res.StatusCode == 451 {
		return errString("GitHub 가 막혔습니다(" + res.Status + " — 회사망 · 보안 장비)")
	}
	return errString("GitHub 답이 이상합니다(" + res.Status + ")")
}

func latestRelease(repo string) (*ghRelease, error) {
	if c, ok := cachedRelease(repo); ok && time.Since(time.Unix(c.Saved, 0)) < relFresh {
		if c.Soon {
			return nil, errNotReleased
		}
		r := c.Rel
		return &r, nil
	}
	req, _ := http.NewRequest("GET", "https://api.github.com/repos/"+storeOwner+"/"+repo+"/releases/latest", nil)
	req.Header.Set("Accept", "application/vnd.github+json")
	res, err := storeHTTP.Do(req)
	if err != nil {
		return nil, apiFail(nil, err)
	}
	defer res.Body.Close()
	if res.StatusCode == 404 {
		relPut(repo, relCache{Saved: time.Now().Unix(), Soon: true})
		return nil, errNotReleased
	}
	if res.StatusCode != 200 {
		return nil, apiFail(res, nil)
	}
	var r ghRelease
	if err := json.NewDecoder(res.Body).Decode(&r); err != nil {
		return nil, errString("GitHub 답을 읽지 못했습니다")
	}
	relPut(repo, relCache{Saved: time.Now().Unix(), Rel: r})
	return &r, nil
}

type errString string

// 아직 GitHub 에 릴리스가 없는 앱 — 목록에 오류 대신 「준비 중」으로 보인다
const errNotReleased = errString("준비 중")

func (e errString) Error() string { return string(e) }

// 받을 파일: 설치 마법사(_Setup.exe) > 그 밖의 exe > zip
func pickAsset(r *ghRelease) *ghAsset {
	for _, want := range []func(string) bool{
		func(n string) bool { return strings.HasSuffix(strings.ToLower(n), "_setup.exe") },
		func(n string) bool { return strings.HasSuffix(strings.ToLower(n), ".exe") },
		func(n string) bool { return strings.HasSuffix(strings.ToLower(n), ".zip") },
	} {
		for i := range r.Assets {
			if want(r.Assets[i].Name) {
				return &r.Assets[i]
			}
		}
	}
	return nil
}

// ── 휴티아 공유 폴더 판(1.7.9) ──
// 휴티아는 GitHub 보다 공유 폴더(OneDrive - 휴롬/HuromHub/hutia_share/release_*/HuTIA_Setup_<판>.exe)에 먼저 올라온다.
// 그 가운데 판 번호가 가장 큰 파일을 잡는다(0.6.1 > 0.6 > 0.5). _unsigned 같은 꼬리가 붙은 시험판은 뺀다.
var hutiaFile = regexp.MustCompile(`(?i)^HuTIA_Setup_(\d+(?:\.\d+)*)\.exe$`)

func hutiaShared() (path, ver string, size int64) {
	var roots []string
	for _, e := range []string{"OneDriveCommercial", "OneDrive"} {
		if v := os.Getenv(e); v != "" {
			roots = append(roots, v)
		}
	}
	if m, _ := filepath.Glob(filepath.Join(os.Getenv("USERPROFILE"), "OneDrive - *")); len(m) > 0 {
		roots = append(roots, m...)
	}
	seen := map[string]bool{}
	for _, r := range roots {
		if seen[strings.ToLower(r)] {
			continue
		}
		seen[strings.ToLower(r)] = true
		files, _ := filepath.Glob(filepath.Join(r, "HuromHub", "hutia_share", "release_*", "HuTIA_Setup_*.exe"))
		for _, f := range files {
			m := hutiaFile.FindStringSubmatch(filepath.Base(f))
			if m == nil {
				continue
			}
			if ver == "" || newerVer(m[1], ver) {
				st, err := os.Stat(f)
				if err != nil {
					continue
				}
				path, ver, size = f, m[1], st.Size()
			}
		}
	}
	return
}

// 휴티아 줄을 공유 폴더 판으로 — GitHub 판보다 새것일 때만
func hutiaPrefer(tag string) (path, ver string, size int64, ok bool) {
	path, ver, size = hutiaShared()
	return path, ver, size, path != "" && (tag == "" || newerVer(ver, tag))
}

func installedPath(exe string) string {
	base := filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs")
	for _, p := range []string{filepath.Join(base, strings.TrimSuffix(exe, ".exe"), exe), filepath.Join(os.Getenv("ProgramFiles"), strings.TrimSuffix(exe, ".exe"), exe)} {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

func routesStore(api func(string, http.HandlerFunc)) {
	js := func(w http.ResponseWriter, v any) { json.NewEncoder(w).Encode(v) }
	api("/api/store", func(w http.ResponseWriter, r *http.Request) {
		type row struct {
			storeApp
			Tag       string `json:"tag"`
			Asset     string `json:"asset"`
			Size      int64  `json:"size"`
			Pub       string `json:"pub"`
			Installed bool   `json:"installed"`
			Cur       string `json:"cur,omitempty"`    // 이 PC 에 깔린 버전(1.7.9)
			Update    bool   `json:"update,omitempty"` // GitHub 쪽이 더 새 버전
			Err       string `json:"err,omitempty"`
			Soon      bool   `json:"soon,omitempty"`
			Note      string `json:"note,omitempty"`   // 실패한 까닭 · 어떤 목록을 썼는지(단추는 켜 둔다)
			Cached    bool   `json:"cached,omitempty"` // 지난번에 받은 목록
			Direct    bool   `json:"direct,omitempty"` // 바로 받기 주소
			Shared    bool   `json:"shared,omitempty"` // 공유 폴더 판(휴티아)
		}
		local := r.URL.Query().Get("local") != ""
		out := make([]row, len(storeApps))
		done := make(chan bool, len(storeApps))
		for i, a := range storeApps {
			go func(i int, a storeApp) {
				x := row{storeApp: a, Installed: installedPath(a.Exe) != ""}
				if a.Repo == "HuLauncher" {
					x.Installed, x.Cur = true, appVersion
				} else if x.Installed {
					x.Cur = regInstalledVer(a.Repo)
				}
				fin := func() {
					if a.Repo == "HuTIA" {
						if p, v, sz, ok := hutiaPrefer(x.Tag); ok {
							x.Tag, x.Asset, x.Size, x.Pub, x.Shared, x.Soon, x.Err, x.Note, x.Direct = "v"+v, filepath.Base(p), sz, "", true, false, "", "", false
						}
					}
					x.Update = x.Installed && x.Cur != "" && x.Tag != "" && newerVer(x.Tag, x.Cur)
					if x.Shared && x.Installed && x.Cur == "" {
						x.Update = true // 판 기록 없이 깔린 옛 휴티아 — 공유 폴더 최신판으로 바꾸게
					}
				}
				fromCache := func() bool {
					c, ok := cachedRelease(a.Repo)
					if !ok {
						return false
					}
					if c.Soon {
						x.Soon = true
					} else if as := pickAsset(&c.Rel); as != nil {
						x.Tag, x.Asset, x.Size, x.Pub, x.Cached = c.Rel.Tag, as.Name, as.Size, c.Rel.Pub, true
					} else {
						return false
					}
					return true
				}
				if local {
					// 처음 그림: 지난번 목록이 있으면 그것으로 단추를 먼저 켠다
					fromCache()
					fin()
					out[i] = x
					done <- true
					return
				}
				if rel, err := latestRelease(a.Repo); err == errNotReleased {
					x.Soon = true
				} else if err != nil {
					if fromCache() {
						if !x.Soon {
							c, _ := cachedRelease(a.Repo)
							x.Note = err.Error() + " · 지난번 목록(" + time.Unix(c.Saved, 0).Format("01-02 15:04") + ")으로 받습니다"
						}
					} else {
						as := directAsset(a.Repo)
						x.Asset, x.Direct = as.Name, true
						x.Note = err.Error() + " · 바로 받기 주소로 받습니다"
					}
				} else if as := pickAsset(rel); as != nil {
					x.Tag, x.Asset, x.Size, x.Pub = rel.Tag, as.Name, as.Size, rel.Pub
				} else {
					x.Tag, x.Err = rel.Tag, "받을 파일이 없습니다"
				}
				fin()
				out[i] = x
				done <- true
			}(i, a)
		}
		// Claude 엔진 줄(1.8.0) — GitHub 가 아니라 이 PC 의 claude --version · npm 등록부 최신판
		cl := make(chan row, 1)
		go func() {
			x := row{storeApp: claudeApp, Asset: "install.ps1"}
			if p := claudePath(); p != "" {
				x.Installed, x.Cur = true, claudeVer(p)
			}
			if c, ok := cachedRelease(claudeKey); ok {
				x.Tag = c.Rel.Tag
			}
			if !local {
				if t, err := claudeLatest(); err == nil {
					x.Tag = t
				} else if x.Tag == "" {
					x.Note = err.Error()
				}
			}
			x.Update = x.Installed && x.Cur != "" && x.Tag != "" && newerVer(x.Tag, x.Cur)
			cl <- x
		}()
		for range storeApps {
			<-done
		}
		out = append(out, <-cl)
		js(w, out)
	})
	api("/api/store/install", func(w http.ResponseWriter, r *http.Request) {
		var a struct{ Repo string }
		json.NewDecoder(r.Body).Decode(&a)
		ok := false
		for _, s := range storeApps {
			ok = ok || s.Repo == a.Repo
		}
		if !ok {
			js(w, map[string]any{"err": "모르는 프로그램입니다"})
			return
		}
		var as *ghAsset
		rel, err := latestRelease(a.Repo)
		if a.Repo == "HuTIA" {
			tag := ""
			if err == nil {
				tag = rel.Tag
			}
			if p, v, _, ok := hutiaPrefer(tag); ok {
				exec.Command("rundll32", "url.dll,FileProtocolHandler", p).Start()
				js(w, map[string]any{"ok": true, "msg": "공유 폴더의 휴티아 " + v + " 설치 창을 띄웠습니다(처음엔 OneDrive 에서 받느라 조금 걸릴 수 있습니다)"})
				return
			}
		}
		if err == errNotReleased {
			js(w, map[string]any{"err": "아직 올라온 설치 파일이 없습니다(준비 중)"})
			return
		} else if err != nil {
			as = directAsset(a.Repo) // API 가 안 되면 한도를 안 쓰는 바로 받기 주소로
		} else if as = pickAsset(rel); as == nil {
			js(w, map[string]any{"err": "받을 파일이 없습니다"})
			return
		}
		dir := filepath.Join(os.TempDir(), "HuLauncher-store")
		os.MkdirAll(dir, 0o755)
		dst := filepath.Join(dir, filepath.Base(as.Name))
		dl := &http.Client{Timeout: 10 * time.Minute}
		res, err := dl.Get(as.URL)
		if err != nil {
			js(w, map[string]any{"err": "받지 못했습니다(인터넷 · 회사망 막힘): " + err.Error()})
			return
		}
		defer res.Body.Close()
		if res.StatusCode == 404 {
			js(w, map[string]any{"err": "아직 올라온 설치 파일이 없습니다(" + as.Name + ")"})
			return
		}
		if res.StatusCode != 200 {
			js(w, map[string]any{"err": "받지 못했습니다(" + res.Status + ")"})
			return
		}
		f, err := os.Create(dst)
		if err != nil {
			js(w, map[string]any{"err": err.Error()})
			return
		}
		_, err = io.Copy(f, res.Body)
		f.Close()
		if err != nil {
			js(w, map[string]any{"err": err.Error()})
			return
		}
		if strings.HasSuffix(strings.ToLower(dst), ".zip") {
			exec.Command("explorer.exe", "/select,", dst).Start()
			js(w, map[string]any{"ok": true, "msg": "받은 zip 을 열었습니다"})
			return
		}
		// 설치 마법사 · 프로그램을 띄운다(사람이 [다음]을 누른다)
		exec.Command("rundll32", "url.dll,FileProtocolHandler", dst).Start()
		js(w, map[string]any{"ok": true, "msg": "설치 창을 띄웠습니다"})
	})
	api("/api/store/updateall", func(w http.ResponseWriter, r *http.Request) {
		js(w, map[string]any{"ok": true, "res": updateAll()})
	})
	api("/api/store/run", func(w http.ResponseWriter, r *http.Request) {
		var a struct{ Repo string }
		json.NewDecoder(r.Body).Decode(&a)
		for _, s := range storeApps {
			if s.Repo == a.Repo {
				if p := installedPath(s.Exe); p != "" {
					exec.Command(p).Start()
					js(w, map[string]any{"ok": true})
					return
				}
			}
		}
		js(w, map[string]any{"err": "설치되어 있지 않습니다"})
	})
}
