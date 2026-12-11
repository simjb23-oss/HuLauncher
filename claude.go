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

// 최신판: npm 등록부의 latest(로그인 · 한도 없음). 30분 저장.
func claudeLatest() (string, error) {
	if c, ok := cachedRelease(claudeKey); ok && time.Since(time.Unix(c.Saved, 0)) < relFresh && c.Rel.Tag != "" {
		return c.Rel.Tag, nil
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
			if err := claudeWindow("Claude 엔진 업데이트", "& '"+strings.ReplaceAll(p, "'", "''")+"' update"); err != nil {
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
		ps := "Write-Host '로그인 화면이 뜨면 안내대로 브라우저에서 로그인하세요. 로그인 화면 없이 바로 입력줄이 뜨면 /login 을 치세요. 다 되면 /exit 로 닫으면 됩니다.'; & '" + strings.ReplaceAll(p, "'", "''") + "'"
		if err := claudeWindow("Claude 로그인", ps); err != nil {
			js(w, map[string]any{"err": err.Error()})
			return
		}
		js(w, map[string]any{"ok": true, "msg": "Claude 로그인 창을 띄웠습니다"})
	})
}
