package main

import (
	"os"
	"path/filepath"
	"testing"
)

// 1.8.9: 설치 마법사로 깐 휴런처에서 옛 「직접 설치」 창이 뜨지 않아야 한다
func TestSelfInstallNoPrompt(t *testing.T) {
	d := t.TempDir()
	a := filepath.Join(d, "HuLauncher.exe")
	os.WriteFile(a, []byte("x"), 0o644)
	if !samePath(a, filepath.Join(d, ".", "HULAUNCHER.EXE")) {
		t.Fatal("대소문자 · 점 경로를 같은 파일로 못 봄")
	}
	if samePath(a, filepath.Join(d, "other.exe")) {
		t.Fatal("다른 파일을 같다고 봄")
	}
	if _, err := os.Stat(filepath.Join(installDir, "unins000.exe")); err == nil && !innoInstalled() {
		t.Fatal("이 PC 는 설치 마법사로 깔렸는데 innoInstalled 가 false")
	}
}
