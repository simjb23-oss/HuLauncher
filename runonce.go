package main

// 1.9.0 런처에서 켜는 프로그램도 하나만: 같은 exe 가 이미 돌고 있으면 새로 띄우지 않고
// 그 프로그램의 창을 앞으로 가져온다(준보 2026-12-17 #REA msg_f3615536 「중복실행 안되게」).

import (
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

type procEntry32 struct {
	Size            uint32
	Usage           uint32
	ProcessID       uint32
	DefaultHeapID   uintptr
	ModuleID        uint32
	Threads         uint32
	ParentProcessID uint32
	PriClassBase    int32
	Flags           uint32
	ExeFile         [260]uint16
}

// runningPids: 전체 경로가 exe 와 같은 프로세스 id 들
func runningPids(exe string) []uint32 {
	want := strings.ToLower(filepath.Clean(exe))
	base := strings.ToLower(filepath.Base(exe))
	snap, _, _ := kernel.NewProc("CreateToolhelp32Snapshot").Call(2, 0) // TH32CS_SNAPPROCESS
	if snap == 0 || snap == ^uintptr(0) {
		return nil
	}
	defer syscall.CloseHandle(syscall.Handle(snap))
	var e procEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	var out []uint32
	first, next := kernel.NewProc("Process32FirstW"), kernel.NewProc("Process32NextW")
	for r, _, _ := first.Call(snap, uintptr(unsafe.Pointer(&e))); r != 0; r, _, _ = next.Call(snap, uintptr(unsafe.Pointer(&e))) {
		if strings.ToLower(syscall.UTF16ToString(e.ExeFile[:])) != base {
			continue
		}
		h, _, _ := kernel.NewProc("OpenProcess").Call(0x1000, 0, uintptr(e.ProcessID)) // QUERY_LIMITED_INFORMATION
		if h == 0 {
			continue
		}
		buf := make([]uint16, 1024)
		n := uint32(len(buf))
		ok, _, _ := kernel.NewProc("QueryFullProcessImageNameW").Call(h, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)))
		syscall.CloseHandle(syscall.Handle(h))
		if ok != 0 && strings.ToLower(filepath.Clean(syscall.UTF16ToString(buf[:n]))) == want {
			out = append(out, e.ProcessID)
		}
	}
	return out
}

// focusPids: 그 프로세스들의 보이는 맨 위 창 하나를 앞으로. 찾으면 true
func focusPids(pids []uint32) bool {
	set := map[uint32]bool{}
	for _, p := range pids {
		set[p] = true
	}
	var found uintptr
	cb := syscall.NewCallback(func(h, _ uintptr) uintptr {
		var pid uint32
		user32.NewProc("GetWindowThreadProcessId").Call(h, uintptr(unsafe.Pointer(&pid)))
		if !set[pid] {
			return 1
		}
		if v, _, _ := user32.NewProc("IsWindowVisible").Call(h); v == 0 {
			return 1
		}
		if o, _, _ := user32.NewProc("GetWindow").Call(h, 4); o != 0 { // GW_OWNER — 딸린 창은 건너뜀
			return 1
		}
		if l, _, _ := user32.NewProc("GetWindowTextLengthW").Call(h); l == 0 {
			return 1
		}
		found = h
		return 0
	})
	user32.NewProc("EnumWindows").Call(cb, 0)
	if found == 0 {
		return false
	}
	if m, _, _ := user32.NewProc("IsIconic").Call(found); m != 0 {
		user32.NewProc("ShowWindow").Call(found, 9) // SW_RESTORE
	}
	user32.NewProc("SetForegroundWindow").Call(found)
	return true
}

// runOnce: 이미 켜져 있으면 창만 앞으로(already=true), 아니면 새로 띄운다
func runOnce(exe string, args ...string) (already bool, err error) {
	if pids := runningPids(exe); len(pids) > 0 {
		focusPids(pids) // 창이 아직 안 떴거나 트레이에만 있어도 두 번째는 띄우지 않는다
		return true, nil
	}
	return false, exec.Command(exe, args...).Start()
}
