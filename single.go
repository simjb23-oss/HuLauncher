package main

// 1.8.5 휴런처는 하나만: 이미 켜져 있으면 이름 있는 이벤트(HuLauncher.Show)로
// 켜진 휴런처에 「창 보여 줘」만 알리고 새 것은 끝난다.

import (
	"os"
	"syscall"
	"unsafe"
)

const showEventName = "HuLauncher.Show"

func showEvent() uintptr {
	n, _ := syscall.UTF16PtrFromString(showEventName)
	h, _, _ := kernel.NewProc("CreateEventW").Call(0, 0, 0, uintptr(unsafe.Pointer(n))) // 자동 리셋
	return h
}

func signalShow() {
	if h := showEvent(); h != 0 {
		kernel.NewProc("SetEvent").Call(h)
		syscall.CloseHandle(syscall.Handle(h))
	}
}

func showListener() {
	h := showEvent()
	if h == 0 || os.Getenv("HUL_NOWINDOW") != "" {
		return
	}
	for {
		r, _, _ := kernel.NewProc("WaitForSingleObject").Call(h, 0xFFFFFFFF)
		if r != 0 {
			return
		}
		showWindow()
	}
}
