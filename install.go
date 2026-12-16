package main

// 설치 · 지우기: 받은 exe 를 처음 실행하면 %LOCALAPPDATA%\Programs\HuLauncher 로 옮겨 깔고
// 시작 메뉴 · 바탕화면 바로가기와 「앱 및 기능」 제거 항목을 만든다(관리자 권한 필요 없음).
import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

const uninstKey = `HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall\HuLauncher`

var installDir = filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "HuLauncher")

func run(name string, args ...string) error {
	c := exec.Command(name, args...)
	hide(c)
	return c.Run()
}

func killOthers() {
	run("taskkill", "/F", "/FI", "PID ne "+itoa(os.Getpid()), "/IM", "HuLauncher.exe")
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	for ; n > 0; n /= 10 {
		s = string(rune('0'+n%10)) + s
	}
	return s
}

func shortcuts(target string, make bool) {
	links := []string{
		filepath.Join(os.Getenv("APPDATA"), `Microsoft\Windows\Start Menu\Programs\휴런처.lnk`),
		filepath.Join(os.Getenv("USERPROFILE"), `Desktop\휴런처.lnk`),
	}
	for _, l := range links {
		os.Remove(l)
		if make {
			ps := "$s=(New-Object -ComObject WScript.Shell).CreateShortcut($env:HU_LNK);$s.TargetPath=$env:HU_EXE;$s.WorkingDirectory=$env:HU_DIR;$s.Description='휴런처 — Alt+Space 업무 도구 모음';$s.Save()"
			c := exec.Command("powershell.exe", "-NoProfile", "-Command", ps)
			c.Env = append(os.Environ(), "HU_LNK="+l, "HU_EXE="+target, "HU_DIR="+filepath.Dir(target))
			hide(c)
			c.Run()
		}
	}
}

// 설치 위치가 아니면 깔고 깐 것을 띄운 뒤 true(이 프로세스는 끝낸다)
func selfInstall() bool {
	if hasArg("--uninstall") {
		uninstall()
		return true
	}
	me, err := os.Executable()
	if err != nil || hasArg("--portable") || os.Getenv("HUL_NOWINDOW") != "" {
		return false
	}
	dst := filepath.Join(installDir, "HuLauncher.exe")
	if samePath(me, dst) {
		return false
	}
	// 1.8.9: 설치 마법사(1.3~)로 깐 휴런처는 어느 폴더든 그대로 쓴다 — 옛 「직접 설치」 창(1.4 글자)이
	// 다른 폴더 · 짧은 경로로 깐 PC 에서 켤 때마다 떴음. 자동 시작(--hidden)에서는 절대 묻지 않는다.
	if hasArg("--hidden") || hasArg("/AUTOUPDATE") {
		return false
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(me), "unins000.exe")); err == nil {
		return false
	}
	if innoInstalled() {
		return false
	}
	if !askBox("휴런처 설치", "휴런처 "+appVersion+" 를 이 PC에 설치합니다.\n\n· 설치 위치: "+installDir+"\n· 바탕화면 · 시작 메뉴에 「휴런처」 바로가기\n· 윈도우를 켜면 자동 시작 (Alt+Space 로 부르기)\n· 관리자 권한은 필요 없습니다\n\n[확인]을 누르면 설치합니다.") {
		return true
	}
	killOthers()
	os.MkdirAll(installDir, 0o755)
	if err := copyFile(me, dst); err != nil {
		msgBox("휴런처 설치", "설치하지 못했습니다: "+err.Error()+"\n받은 파일을 그대로 실행합니다.")
		return false
	}
	shortcuts(dst, true)
	ver := appVersion
	for k, v := range map[string]string{"DisplayName": "휴런처", "DisplayVersion": ver, "Publisher": "휴롬", "DisplayIcon": dst, "InstallLocation": installDir, "UninstallString": `"` + dst + `" --uninstall`} {
		run("reg.exe", "add", uninstKey, "/v", k, "/d", v, "/f")
	}
	run("reg.exe", "add", uninstKey, "/v", "NoModify", "/t", "REG_DWORD", "/d", "1", "/f")
	autostartExe = dst
	setAutostart(true)
	exec.Command(dst).Start()
	msgBox("휴런처 설치 완료", "휴런처를 설치했습니다.\n\n· 바탕화면과 시작 메뉴에 「휴런처」가 생겼습니다.\n· 어디서든 Alt+Space 로 부를 수 있습니다.\n· 윈도우를 켜면 자동으로 시작합니다(설정에서 끌 수 있음).\n· 지우기: 설정 > 앱 > 설치된 앱 > 휴런처\n\n받은 설치 파일은 지워도 됩니다.")
	return true
}

func uninstall() {
	killOthers()
	setAutostart(false)
	shortcuts("", false)
	run("reg.exe", "delete", uninstKey, "/f")
	msgBox("휴런처", "휴런처를 지웠습니다. 메모 · 설정은 %LOCALAPPDATA%\\HuLauncher 에 남아 있습니다.")
	// 실행 중인 자기 자신은 끝난 뒤 지운다
	c := exec.Command("cmd.exe", "/c", "ping -n 3 127.0.0.1 >nul & rmdir /s /q \""+installDir+"\"")
	hide(c)
	c.Start()
}

func copyFile(a, b string) error {
	in, err := os.Open(a)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := b + ".new"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err = io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	out.Close()
	os.Remove(b)
	return os.Rename(tmp, b)
}

// 확인 · 취소 창. 확인이면 true
func askBox(t, m string) bool {
	a, _ := syscall.UTF16PtrFromString(T(t))
	b, _ := syscall.UTF16PtrFromString(T(m))
	r, _, _ := user32.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(b)), uintptr(unsafe.Pointer(a)), 0x41)
	return r == 1
}

// 같은 파일인가 — 짧은 경로(8.3) · 대소문자 · 링크가 달라도 같은 파일이면 같다고 본다.
func samePath(a, b string) bool {
	if strings.EqualFold(filepath.Clean(a), filepath.Clean(b)) {
		return true
	}
	if ra, err := filepath.EvalSymlinks(a); err == nil {
		if rb, err := filepath.EvalSymlinks(b); err == nil && strings.EqualFold(filepath.Clean(ra), filepath.Clean(rb)) {
			return true
		}
	}
	fa, err1 := os.Stat(a)
	fb, err2 := os.Stat(b)
	return err1 == nil && err2 == nil && os.SameFile(fa, fb)
}

// 설치 마법사(Inno)로 깔린 기록이 있나 — 있으면 직접 설치 창을 띄우지 않는다.
func innoInstalled() bool {
	for _, root := range []string{`HKCU`, `HKLM`} {
		if run("reg.exe", "query", root+`\Software\Microsoft\Windows\CurrentVersion\Uninstall\{6E2B8C1A-7F4D-4B9E-9C3A-HULAUNCHER01}_is1`) == nil {
			return true
		}
	}
	out, err := hiddenCmd("reg", "query", `HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall`, "/s", "/f", "HuLauncher.exe", "/d").Output()
	return err == nil && strings.Contains(strings.ToLower(string(out)), "unins")
}
