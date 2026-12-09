package main

// 작업 표시줄 오른쪽 아래(알림 영역)의 휴런처 아이콘.
// 왼쪽 누르면 창 열기, 오른쪽 누르면 [열기 · 끝내기] 메뉴.

import (
	_ "embed"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

//go:embed tray.ico
var trayIco []byte

type notifyIconData struct {
	cbSize           uint32
	hWnd             uintptr
	uID              uint32
	uFlags           uint32
	uCallbackMessage uint32
	hIcon            uintptr
	szTip            [128]uint16
	dwState          uint32
	dwStateMask      uint32
	szInfo           [256]uint16
	uVersion         uint32
	szInfoTitle      [64]uint16
	dwInfoFlags      uint32
	guidItem         [16]byte
	hBalloonIcon     uintptr
}

type wndClassEx struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

const (
	wmTray      = 0x8001 // WM_APP+1
	trayOpen    = 1
	trayQuit    = 2
	wmLButtonUp = 0x0202
	wmRButtonUp = 0x0205
	wmCommand   = 0x0111
	nimAdd      = 0
	nimModify   = 1
	nimDelete   = 2
	nifMessage  = 1
	nifIcon     = 2
	nifTip      = 4
)

var (
	shell32    = syscall.NewLazyDLL("shell32.dll")
	trayNid    notifyIconData
	taskbarMsg uintptr
)

func trayIcon() uintptr {
	p := filepath.Join(dataDir, "tray.ico")
	os.WriteFile(p, trayIco, 0o644)
	s, _ := syscall.UTF16PtrFromString(p)
	h, _, _ := user32.NewProc("LoadImageW").Call(0, uintptr(unsafe.Pointer(s)), 1, 0, 0, 0x10|0x40) // IMAGE_ICON, LR_LOADFROMFILE|LR_DEFAULTSIZE
	return h
}

func trayProc(hwnd, msg, wp, lp uintptr) uintptr {
	switch {
	case msg == wmTray && (lp == wmLButtonUp):
		go showWindow()
		return 0
	case msg == wmTray && lp == wmRButtonUp:
		m, _, _ := user32.NewProc("CreatePopupMenu").Call()
		add := user32.NewProc("AppendMenuW")
		a, _ := syscall.UTF16PtrFromString(T("휴런처 열기") + "  (" + hotkeyName + ")")
		b, _ := syscall.UTF16PtrFromString(T("끝내기"))
		add.Call(m, 0, trayOpen, uintptr(unsafe.Pointer(a)))
		add.Call(m, 0x800, 0, 0) // 구분선
		add.Call(m, 0, trayQuit, uintptr(unsafe.Pointer(b)))
		var pt [2]int32
		user32.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&pt)))
		user32.NewProc("SetForegroundWindow").Call(hwnd)
		user32.NewProc("TrackPopupMenu").Call(m, 0, uintptr(pt[0]), uintptr(pt[1]), 0, hwnd, 0)
		user32.NewProc("DestroyMenu").Call(m)
		return 0
	case msg == wmCommand && wp&0xffff == trayOpen:
		go showWindow()
		return 0
	case msg == wmCommand && wp&0xffff == trayQuit:
		quitApp()
	case taskbarMsg != 0 && msg == taskbarMsg: // 탐색기가 다시 켜지면 아이콘을 다시 단다
		shell32.NewProc("Shell_NotifyIconW").Call(nimAdd, uintptr(unsafe.Pointer(&trayNid)))
		return 0
	}
	r, _, _ := user32.NewProc("DefWindowProcW").Call(hwnd, msg, wp, lp)
	return r
}

// 알림 영역 아이콘을 달고 그 창의 메시지를 돌린다(따로 고루틴에서 부른다)
func trayLoop() {
	runtime.LockOSThread()
	cls, _ := syscall.UTF16PtrFromString("HuLauncherTray")
	inst, _, _ := kernel.NewProc("GetModuleHandleW").Call(0)
	wc := wndClassEx{lpfnWndProc: syscall.NewCallback(trayProc), hInstance: inst, lpszClassName: cls}
	wc.cbSize = uint32(unsafe.Sizeof(wc))
	user32.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&wc)))
	hwnd, _, _ := user32.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(cls)), 0, 0, 0, 0, 0, 0, 0, inst, 0)
	if hwnd == 0 {
		return
	}
	tb, _ := syscall.UTF16PtrFromString("TaskbarCreated")
	taskbarMsg, _, _ = user32.NewProc("RegisterWindowMessageW").Call(uintptr(unsafe.Pointer(tb)))

	trayNid.cbSize = uint32(unsafe.Sizeof(trayNid))
	trayNid.hWnd = hwnd
	trayNid.uID = 1
	trayNid.uFlags = nifMessage | nifIcon | nifTip
	trayNid.uCallbackMessage = wmTray
	trayNid.hIcon = trayIcon()
	tip, _ := syscall.UTF16FromString(T("휴런처") + " — " + hotkeyName)
	copy(trayNid.szTip[:], tip)
	shell32.NewProc("Shell_NotifyIconW").Call(nimAdd, uintptr(unsafe.Pointer(&trayNid)))

	type msg struct {
		hwnd    uintptr
		message uint32
		wParam  uintptr
		lParam  uintptr
		time    uint32
		pt      [2]int32
	}
	var m msg
	get, tr, dp := user32.NewProc("GetMessageW"), user32.NewProc("TranslateMessage"), user32.NewProc("DispatchMessageW")
	for {
		if r, _, _ := get.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0); int32(r) <= 0 {
			return
		}
		tr.Call(uintptr(unsafe.Pointer(&m)))
		dp.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func quitApp() {
	shell32.NewProc("Shell_NotifyIconW").Call(nimDelete, uintptr(unsafe.Pointer(&trayNid)))
	if winCmd != nil && winCmd.Process != nil {
		winCmd.Process.Kill()
	}
	os.Exit(0)
}
