package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// 깔린 버전 · GitHub 버전 · 업데이트 표시(1.7.9)
func TestStoreUpdateFlag(t *testing.T) {
	resetCache(t)
	now := time.Now().Unix()
	relPut("HuView", relCache{Saved: now, Rel: ghRelease{Tag: "v9.9", Assets: []ghAsset{{Name: "HuView_Setup.exe", URL: "x"}}}})
	relPut("HuLauncher", relCache{Saved: now, Rel: ghRelease{Tag: "v" + appVersion, Assets: []ghAsset{{Name: "HuLauncher_Setup.exe", URL: "x"}}}})
	mux := http.NewServeMux()
	routesStore(func(p string, f http.HandlerFunc) { mux.HandleFunc(p, f) })
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/store?local=1", nil))
	var rows []struct {
		Repo, Tag, Cur    string
		Installed, Update bool
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &rows); err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		switch r.Repo {
		case "HuLauncher":
			if r.Cur != appVersion || !r.Installed || r.Update {
				t.Errorf("휴런처: %+v", r)
			}
		case "HuView":
			if r.Installed || r.Update || r.Tag != "v9.9" {
				t.Errorf("안 깔린 휴뷰는 업데이트 표시가 없어야: %+v", r)
			}
		}
	}
}

// 이 PC · 실제 GitHub 로 목록을 찍어 본다(HULIVE=1 일 때만)
func TestStoreLive(t *testing.T) {
	if os.Getenv("HULIVE") == "" {
		t.Skip()
	}
	mux := http.NewServeMux()
	routesStore(func(p string, f http.HandlerFunc) { mux.HandleFunc(p, f) })
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/store", nil))
	var rows []map[string]any
	json.Unmarshal(rec.Body.Bytes(), &rows)
	for _, r := range rows {
		t.Logf("%-10v 이 PC=%-8v GitHub=%-8v 깔림=%v 업데이트=%v %v", r["repo"], r["cur"], r["tag"], r["installed"], r["update"], r["note"])
	}
}

// 휴티아: 공유 폴더 release_* 가운데 판 번호가 가장 큰 파일(1.7.9)
func TestHutiaShared(t *testing.T) {
	od := t.TempDir()
	os.Setenv("OneDriveCommercial", od)
	os.Setenv("OneDrive", "")
	os.Setenv("USERPROFILE", t.TempDir())
	mk := func(dir, name string) {
		d := filepath.Join(od, "HuromHub", "hutia_share", dir)
		os.MkdirAll(d, 0o755)
		os.WriteFile(filepath.Join(d, name), []byte("x"), 0o644)
	}
	mk("release_0.5", "HuTIA_Setup_0.5.exe")
	mk("release_0.6", "HuTIA_Setup_0.6.exe")
	mk("release_0.6", "HuTIA_Setup_0.10_unsigned_1201.exe")
	mk("release", "HuTIA_Setup_0.9.exe")
	if _, v, _ := hutiaShared(); v != "0.6" {
		t.Fatalf("0.6 이어야: %q", v)
	}
	mk("release_0.6", "HuTIA_Setup_0.6.1.exe")
	if _, v, _ := hutiaShared(); v != "0.6.1" {
		t.Fatalf("0.6.1 이어야: %q", v)
	}
	if _, _, _, ok := hutiaPrefer("v0.4"); !ok {
		t.Fatal("GitHub 0.4 보다 공유 0.6.1 을 골라야")
	}
	if _, _, _, ok := hutiaPrefer("v0.7"); ok {
		t.Fatal("GitHub 0.7 이 더 새것이면 GitHub")
	}
}

// Claude 엔진 줄(1.8.0): 목록 끝에 붙고, 깔린 판 · 최신판을 읽는다(HULIVE=1)
func TestClaudeRowLive(t *testing.T) {
	if os.Getenv("HULIVE") == "" {
		t.Skip()
	}
	mux := http.NewServeMux()
	routesStore(func(p string, f http.HandlerFunc) { mux.HandleFunc(p, f) })
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/store", nil))
	var rows []map[string]any
	json.Unmarshal(rec.Body.Bytes(), &rows)
	last := rows[len(rows)-1]
	if last["repo"] != claudeKey {
		t.Fatalf("끝 줄이 Claude 엔진이 아님: %v", last["repo"])
	}
	t.Logf("Claude 엔진 이 PC=%v 최신=%v 깔림=%v 업데이트=%v 길=%s", last["cur"], last["tag"], last["installed"], last["update"], claudePath())
}
