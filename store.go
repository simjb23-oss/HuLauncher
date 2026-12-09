package main

// 휴프로그램받기: GitHub 릴리스(simjb23-oss/…)에서 휴롬 사내 프로그램의 최신판을 받아 설치한다.

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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

func latestRelease(repo string) (*ghRelease, error) {
	req, _ := http.NewRequest("GET", "https://api.github.com/repos/"+storeOwner+"/"+repo+"/releases/latest", nil)
	req.Header.Set("Accept", "application/vnd.github+json")
	res, err := storeHTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode == 404 {
		return nil, errNotReleased
	}
	if res.StatusCode != 200 {
		return nil, errString("GitHub " + res.Status)
	}
	var r ghRelease
	return &r, json.NewDecoder(res.Body).Decode(&r)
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
			Err       string `json:"err,omitempty"`
			Soon      bool   `json:"soon,omitempty"`
		}
		local := r.URL.Query().Get("local") != ""
		out := make([]row, len(storeApps))
		done := make(chan bool, len(storeApps))
		for i, a := range storeApps {
			go func(i int, a storeApp) {
				x := row{storeApp: a, Installed: installedPath(a.Exe) != ""}
				if local {
					x.Tag = regInstalledVer(a.Repo)
					out[i] = x
					done <- true
					return
				}
				if rel, err := latestRelease(a.Repo); err == errNotReleased {
					x.Soon = true
				} else if err != nil {
					x.Err = err.Error()
				} else if as := pickAsset(rel); as != nil {
					x.Tag, x.Asset, x.Size, x.Pub = rel.Tag, as.Name, as.Size, rel.Pub
				} else {
					x.Tag, x.Err = rel.Tag, "받을 파일이 없습니다"
				}
				out[i] = x
				done <- true
			}(i, a)
		}
		for range storeApps {
			<-done
		}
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
		rel, err := latestRelease(a.Repo)
		if err != nil {
			js(w, map[string]any{"err": err.Error()})
			return
		}
		as := pickAsset(rel)
		if as == nil {
			js(w, map[string]any{"err": "받을 파일이 없습니다"})
			return
		}
		dir := filepath.Join(os.TempDir(), "HuLauncher-store")
		os.MkdirAll(dir, 0o755)
		dst := filepath.Join(dir, filepath.Base(as.Name))
		dl := &http.Client{Timeout: 10 * time.Minute}
		res, err := dl.Get(as.URL)
		if err != nil {
			js(w, map[string]any{"err": err.Error()})
			return
		}
		defer res.Body.Close()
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
