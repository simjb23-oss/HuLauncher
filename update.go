package main

// 자동 업데이트: 켤 때와 6시간마다 GitHub 최신판을 보고, 더 새 판이면 설치 마법사를 조용히 돌려 바꾼 뒤 다시 켠다.

import (
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const appVersion = "1.6"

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

func checkUpdate() {
	me, _ := os.Executable()
	if !strings.EqualFold(filepath.Clean(me), filepath.Join(installDir, "HuLauncher.exe")) {
		return // 설치본에서만 (개발 · --portable 실행은 건너뜀)
	}
	r, err := latestRelease("HuLauncher")
	if err != nil || !newerVer(r.Tag, appVersion) {
		return
	}
	var as *ghAsset
	for i := range r.Assets {
		if strings.EqualFold(r.Assets[i].Name, "HuLauncher_Setup.exe") {
			as = &r.Assets[i]
		}
	}
	if as == nil {
		return
	}
	dst := filepath.Join(os.TempDir(), "HuLauncher_Setup_"+strings.TrimPrefix(r.Tag, "v")+".exe")
	dl := &http.Client{Timeout: 5 * time.Minute}
	res, err := dl.Get(as.URL)
	if err != nil {
		return
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return
	}
	f, err := os.Create(dst)
	if err != nil {
		return
	}
	n, err := io.Copy(f, res.Body)
	f.Close()
	if err != nil || (as.Size > 0 && n != as.Size) {
		os.Remove(dst)
		return
	}
	// 설치 마법사가 휴런처를 닫고 바꾼 뒤 /AUTOUPDATE 면 다시 켜 준다
	exec.Command(dst, "/VERYSILENT", "/SUPPRESSMSGBOXES", "/NORESTART", "/AUTOUPDATE").Start()
}

func updateLoop() {
	time.Sleep(20 * time.Second)
	for {
		checkUpdate()
		time.Sleep(6 * time.Hour)
	}
}
