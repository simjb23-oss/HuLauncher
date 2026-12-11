package main

// 자동 업데이트: 켤 때와 6시간마다 GitHub 최신판을 보고, 더 새 판이면 설치 마법사를 조용히 돌려 바꾼 뒤 다시 켠다.

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const appVersion = "1.8.3"

// "v1.4.1" > "1.4" 처럼 숫자 마디로 비교
func newerVer(a, b string) bool {
	pa, pb := strings.Split(strings.TrimPrefix(a, "v"), "."), strings.Split(strings.TrimPrefix(b, "v"), ".")
	for i := 0; i < len(pa) || i < len(pb); i++ {
		var x, y int
		if i < len(pa) {
			x, _ = strconv.Atoi(pa[i])
		}
		if i < len(pb) {
			y, _ = strconv.Atoi(pb[i])
		}
		if x != y {
			return x > y
		}
	}
	return false
}

func autoUpdateOn() bool {
	_, err := os.Stat(filepath.Join(dataDir, "no-auto-update"))
	return err != nil
}

func checkUpdate() { doUpdate(false) }

// force=true 는 설정의 [지금 확인]: 끈 상태라도 확인하고 결과를 글로 돌려준다
func doUpdate(force bool) string {
	if !force && !autoUpdateOn() {
		return ""
	}
	me, _ := os.Executable()
	if !strings.EqualFold(filepath.Clean(me), filepath.Join(installDir, "HuLauncher.exe")) {
		return "설치본에서만 업데이트합니다" // 개발 · --portable 실행은 건너뜀
	}
	r, err := latestRelease("HuLauncher")
	if err != nil {
		return "GitHub 에 연결하지 못했습니다"
	}
	if !newerVer(r.Tag, appVersion) {
		return "최신판입니다"
	}
	var as *ghAsset
	for i := range r.Assets {
		if strings.EqualFold(r.Assets[i].Name, "HuLauncher_Setup.exe") {
			as = &r.Assets[i]
		}
	}
	if as == nil {
		return "GitHub 에 연결하지 못했습니다"
	}
	dst := filepath.Join(os.TempDir(), "HuLauncher_Setup_"+strings.TrimPrefix(r.Tag, "v")+".exe")
	dl := &http.Client{Timeout: 5 * time.Minute}
	res, err := dl.Get(as.URL)
	if err != nil {
		return "GitHub 에 연결하지 못했습니다"
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return "GitHub 에 연결하지 못했습니다"
	}
	f, err := os.Create(dst)
	if err != nil {
		return "GitHub 에 연결하지 못했습니다"
	}
	n, err := io.Copy(f, res.Body)
	f.Close()
	if err != nil || (as.Size > 0 && !as.Approx && n != as.Size) {
		os.Remove(dst)
		return "GitHub 에 연결하지 못했습니다"
	}
	// 설치 마법사가 휴런처를 닫고 바꾼 뒤 /AUTOUPDATE 면 다시 켜 준다
	if exec.Command(dst, "/VERYSILENT", "/SUPPRESSMSGBOXES", "/NORESTART", setupLang(), "/AUTOUPDATE").Start() == nil {
		go func() { time.Sleep(time.Second); quitApp() }() // 설치 마법사가 파일을 바꾸고 다시 켜 준다
		return "새 판을 받아 설치합니다. 잠시 뒤 휴런처가 다시 켜집니다"
	}
	return "GitHub 에 연결하지 못했습니다"
}

func updateLoop() {
	time.Sleep(20 * time.Second)
	for {
		checkUpdate()
		if autoUpdateOn() {
			updateOthers()
		}
		time.Sleep(6 * time.Hour)
	}
}

// 깔려 있는 다른 휴롬 프로그램(휴압축 · 휴뷰 …)도 같이 최신판으로 바꾼다. 쓰는 중이면 다음 번으로 미룬다.
func regInstalledVer(name string) string {
	for _, root := range []string{`HKCU`, `HKLM`, `HKLM\SOFTWARE\WOW6432Node`} {
		key := root + `\Software\Microsoft\Windows\CurrentVersion\Uninstall`
		if root == `HKLM\SOFTWARE\WOW6432Node` {
			key = root + `\Microsoft\Windows\CurrentVersion\Uninstall`
		}
		out, err := hiddenCmd("reg", "query", key, "/s", "/f", `\`+name+`\`, "/d").Output()
		if err != nil {
			continue
		}
		for _, ln := range strings.Split(string(out), "\n") {
			ln = strings.TrimSpace(ln)
			if !strings.HasPrefix(ln, "HKEY_") {
				continue
			}
			v, err := hiddenCmd("reg", "query", ln, "/v", "DisplayVersion").Output()
			if err != nil {
				continue
			}
			for _, l := range strings.Split(string(v), "\n") {
				if f := strings.Fields(l); len(f) >= 3 && f[0] == "DisplayVersion" {
					return f[len(f)-1]
				}
			}
		}
	}
	return ""
}

func isRunning(exe string) bool {
	out, _ := hiddenCmd("tasklist", "/FI", "IMAGENAME eq "+exe, "/NH").Output()
	return strings.Contains(strings.ToLower(string(out)), strings.ToLower(exe))
}

// 조용히 깔 때 설치 언어를 정해 준다 — 휴티아처럼 언어 고르는 창을 늘 띄우는 설치 파일은 /LANG 없이는 그 창에서 멈춘다(1.8.1).
// 휴롬 설치 파일은 모두 ko · en 이 있다(zh 는 없는 것도 있어 en 으로).
func setupLang() string {
	if uiLang == "ko" {
		return "/LANG=ko"
	}
	return "/LANG=en"
}

func updateOthers() { updateAll() }

// 깔린 휴롬 프로그램 중 GitHub 쪽이 새것인 것을 조용히 설치한다(휴런처 자신은 뺀다). 결과를 사람이 읽을 줄로 돌려준다.
func updateAll() []string {
	var res []string
	for _, a := range storeApps {
		if a.Repo == "HuLauncher" || installedPath(a.Exe) == "" {
			continue
		}
		cur := regInstalledVer(a.Repo)
		r, err := latestRelease(a.Repo)
		if a.Repo == "HuTIA" && cur != "" {
			tag := ""
			if err == nil {
				tag = r.Tag
			}
			if p, v, _, ok := hutiaPrefer(tag); ok {
				if !newerVer(v, cur) {
					continue
				}
				if isRunning(a.Exe) {
					res = append(res, a.Name+": 쓰는 중이라 건너뜀(끄고 다시)")
					continue
				}
				if exec.Command(p, "/VERYSILENT", "/SUPPRESSMSGBOXES", "/NORESTART", setupLang()).Run() != nil {
					res = append(res, a.Name+": 설치 실패")
				} else {
					res = append(res, a.Name+": "+cur+" → "+v)
				}
				continue
			}
		}
		if err != nil || cur == "" || !newerVer(r.Tag, cur) {
			continue
		}
		if isRunning(a.Exe) {
			res = append(res, a.Name+": 쓰는 중이라 건너뜀(끄고 다시)")
			continue
		}
		as := pickAsset(r)
		if as == nil || !strings.HasSuffix(strings.ToLower(as.Name), "_setup.exe") {
			res = append(res, a.Name+": 설치 파일이 없음")
			continue
		}
		dst := filepath.Join(os.TempDir(), a.Repo+"_Setup_"+strings.TrimPrefix(r.Tag, "v")+".exe")
		if downloadTo(as, dst) != nil {
			res = append(res, a.Name+": 받지 못함")
			continue
		}
		c := exec.Command(dst, "/VERYSILENT", "/SUPPRESSMSGBOXES", "/NORESTART", setupLang())
		if c.Run() != nil {
			res = append(res, a.Name+": 설치 실패")
		} else {
			res = append(res, a.Name+": "+cur+" → "+strings.TrimPrefix(r.Tag, "v"))
		}
		os.Remove(dst)
	}
	return res
}

func downloadTo(as *ghAsset, dst string) error {
	res, err := (&http.Client{Timeout: 10 * time.Minute}).Get(as.URL)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return errString("http " + res.Status)
	}
	f, err := os.Create(dst)
	if err != nil {
		return err
	}
	n, err := io.Copy(f, res.Body)
	f.Close()
	if err == nil && as.Size > 0 && !as.Approx && n != as.Size {
		err = errString("size")
	}
	if err != nil {
		os.Remove(dst)
	}
	return err
}

func hiddenCmd(name string, args ...string) *exec.Cmd {
	c := exec.Command(name, args...)
	hide(c)
	return c
}

const runKey = `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`

func routesSettings(api func(string, http.HandlerFunc)) {
	api("/api/settings", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			var a struct{ AutoUpdate, AutoStart bool }
			json.NewDecoder(r.Body).Decode(&a)
			flag := filepath.Join(dataDir, "no-auto-update")
			if a.AutoUpdate {
				os.Remove(flag)
			} else {
				os.WriteFile(flag, nil, 0o644)
			}
			if a.AutoStart {
				hiddenCmd("reg", "add", runKey, "/v", "HuLauncher", "/t", "REG_SZ", "/d", `"`+filepath.Join(installDir, "HuLauncher.exe")+`" --hidden`, "/f").Run()
			} else {
				hiddenCmd("reg", "delete", runKey, "/v", "HuLauncher", "/f").Run()
			}
		}
		st := hiddenCmd("reg", "query", runKey, "/v", "HuLauncher").Run() == nil
		json.NewEncoder(w).Encode(map[string]any{"ver": appVersion, "hotkey": hotkeyName, "autoUpdate": autoUpdateOn(), "autoStart": st, "dir": installDir, "lang": sysLang()})
	})
	api("/api/update/check", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{"msg": T(doUpdate(true))})
	})
}
