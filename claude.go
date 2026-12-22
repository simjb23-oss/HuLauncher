package main

// Claude 엔진(1.8.0): 휴티아 AI 입력줄이 쓰는 Claude Code CLI 를 휴롬 프로그램 목록에서 깔고 · 판을 보고 · 로그인한다.
// 설치는 공식 스크립트(https://claude.ai/install.ps1) — npm · Node 없이 사용자 폴더(%USERPROFILE%\.local\bin)에 깔린다.

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const claudeKey = "ClaudeCode" // 목록 · 받은 목록 저장에 쓰는 이름

var claudeApp = storeApp{claudeKey, "Claude 엔진", "휴티아 AI 입력줄이 쓰는 Claude (깐 뒤 [로그인] 한 번)", "claude.exe"}

// 깔린 claude 를 찾는다: 공식 설치 자리 > PATH(npm 판 포함)
func claudePath() string {
	p := filepath.Join(os.Getenv("USERPROFILE"), ".local", "bin", "claude.exe")
	if _, err := os.Stat(p); err == nil {
		return p
	}
	if p, err := exec.LookPath("claude"); err == nil {
		return p
	}
	return ""
}

// 「2.1.332 (Claude Code)」 → 2.1.332
func claudeVer(p string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, p, "--version")
	hide(c)
	out, err := c.Output()
	if err != nil {
		return ""
	}
	if f := strings.Fields(string(out)); len(f) > 0 {
		return f[0]
	}
	return ""
}

// 로그인 상태(1.9.2): `claude auth status` 의 loggedIn — "ok" · "need", 못 읽으면 ""
func claudeLogin(p string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, p, "auth", "status")
	hide(c)
	out, _ := c.Output()
	var v struct {
		LoggedIn *bool `json:"loggedIn"`
	}
	if json.Unmarshal(out, &v) != nil || v.LoggedIn == nil {
		return ""
	}
	if *v.LoggedIn {
		return "ok"
	}
	return "need"
}

// 최신판(1.9.2): `claude update` 가 실제로 받는 공식 채널(latest)을 먼저, 안 되면 npm 등록부. 30분 저장.
const claudeDist = "https://storage.googleapis.com/claude-code-dist-86c565f3-f756-42ad-8dfa-d59b1c096819/claude-code-releases/latest"

func claudeLatest() (string, error) {
	if c, ok := cachedRelease(claudeKey); ok && time.Since(time.Unix(c.Saved, 0)) < relFresh && c.Rel.Tag != "" {
		return c.Rel.Tag, nil
	}
	if res, err := storeHTTP.Get(claudeDist); err == nil {
		b := make([]byte, 64)
		n, _ := res.Body.Read(b)
		res.Body.Close()
		if v := strings.TrimSpace(string(b[:n])); res.StatusCode == 200 && v != "" && strings.Count(v, ".") == 2 && len(v) < 20 {
			relPut(claudeKey, relCache{Saved: time.Now().Unix(), Rel: ghRelease{Tag: "v" + v}})
			return "v" + v, nil
		}
	}
	res, err := storeHTTP.Get("https://registry.npmjs.org/@anthropic-ai/claude-code/latest")
	if err != nil {
		return "", apiFail(nil, err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return "", errString("Claude 최신판을 읽지 못했습니다(" + res.Status + ")")
	}
	var v struct{ Version string }
	if json.NewDecoder(res.Body).Decode(&v) != nil || v.Version == "" {
		return "", errString("Claude 최신판을 읽지 못했습니다")
	}
	relPut(claudeKey, relCache{Saved: time.Now().Unix(), Rel: ghRelease{Tag: "v" + v.Version}})
	return "v" + v.Version, nil
}

// 새 창에서 돌린다 — 설치 · 로그인은 사람이 보고 답해야 한다
func claudeWindow(title, ps string) error {
	return exec.Command("cmd", "/c", "start", title, "powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-NoExit", "-Command", ps).Start()
}

func routesClaude(api func(string, http.HandlerFunc)) {
	js := func(w http.ResponseWriter, v any) { json.NewEncoder(w).Encode(v) }
	api("/api/claude/install", func(w http.ResponseWriter, r *http.Request) {
		if p := claudePath(); p != "" {
			// 이미 있으면 자체 업데이트
			if err := claudeWindow("Claude 엔진 업데이트", "& '"+strings.ReplaceAll(p, "'", "''")+"' update; Write-Host ''; Write-Host '다 됐으면 이 창을 닫으세요 — 휴런처 목록은 잠시 뒤 저절로 다시 읽힙니다.'"); err != nil {
				js(w, map[string]any{"err": err.Error()})
				return
			}
			js(w, map[string]any{"ok": true, "msg": "Claude 엔진 업데이트 창을 띄웠습니다"})
			return
		}
		ps := "Write-Host 'Claude 엔진을 까는 중입니다 (사용자 폴더, 관리자 권한 없음)…'; irm https://claude.ai/install.ps1 | iex; " +
			"Write-Host ''; Write-Host '다 깔렸으면 이 창을 닫고 휴런처의 [로그인]을 누르세요.'"
		if err := claudeWindow("Claude 엔진 설치", ps); err != nil {
			js(w, map[string]any{"err": err.Error()})
			return
		}
		js(w, map[string]any{"ok": true, "msg": "Claude 엔진 설치 창을 띄웠습니다 — 끝나면 [로그인]을 누르세요"})
	})
	api("/api/claude/login", func(w http.ResponseWriter, r *http.Request) {
		p := claudePath()
		if p == "" {
			js(w, map[string]any{"err": "Claude 엔진이 아직 없습니다 — 설치 창이 끝난 뒤 다시 눌러 주세요"})
			return
		}
		// 1.9.2: 대화 창(claude)은 만료된 로그인이 남아 있으면 로그인 화면을 안 띄운다 → auth login 으로 바로 로그인
		ps := "Write-Host '브라우저가 열리면 Claude 계정으로 로그인하세요. 다 되면 이 창을 닫으면 됩니다.'; & '" + strings.ReplaceAll(p, "'", "''") + "' auth login; Write-Host ''; & '" + strings.ReplaceAll(p, "'", "''") + "' auth status --text"
		if err := claudeWindow("Claude 로그인", ps); err != nil {
			js(w, map[string]any{"err": err.Error()})
			return
		}
		js(w, map[string]any{"ok": true, "msg": "Claude 로그인 창을 띄웠습니다"})
	})
}
