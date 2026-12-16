package main

import (
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestRunningPidsSelf(t *testing.T) {
	me, _ := os.Executable()
	if len(runningPids(me)) == 0 {
		t.Fatal("내 프로세스를 못 찾음")
	}
	if len(runningPids(`C:\없는\폴더\x.exe`)) != 0 {
		t.Fatal("없는 exe 를 찾았다고 함")
	}
}

func TestRunOnceSecondIsBlocked(t *testing.T) {
	exe := `C:\Windows\System32\PING.EXE`
	c := exec.Command(exe, "-n", "20", "127.0.0.1")
	if err := c.Start(); err != nil {
		t.Skip(err)
	}
	defer c.Process.Kill()
	time.Sleep(300 * time.Millisecond)
	already, err := runOnce(exe, "-n", "1", "127.0.0.1")
	if err != nil || !already {
		t.Fatalf("이미 켜진 프로그램을 또 띄움: already=%v err=%v", already, err)
	}
}
