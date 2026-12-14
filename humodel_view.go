package main

// 휴모델을 런처 안에서 바로 보기(1.8.8, 2026-12-14 심준보 「브라우저 안 열리고 런처 안에」)
// 공유 폴더 hutia_share/휴모델/휴모델.html(그림 든 한 장)을 그대로 내준다 — 늘 공유 폴더의 최신 판.
import (
	"net/http"
	"os"
	"path/filepath"
)

func humodelPagePath() string {
	var roots []string
	for _, e := range []string{"OneDriveCommercial", "OneDrive"} {
		if v := os.Getenv(e); v != "" {
			roots = append(roots, v)
		}
	}
	if m, _ := filepath.Glob(filepath.Join(os.Getenv("USERPROFILE"), "OneDrive - *")); len(m) > 0 {
		roots = append(roots, m...)
	}
	for _, r := range roots {
		p := filepath.Join(r, "HuromHub", "hutia_share", "휴모델", "휴모델.html")
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	return ""
}

func routesHumodel(api func(string, http.HandlerFunc)) {
	api("/api/humodel/page", func(w http.ResponseWriter, r *http.Request) {
		p := humodelPagePath()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		if p == "" {
			w.WriteHeader(404)
			w.Write([]byte(`<meta charset="utf-8"><body style="font-family:'Malgun Gothic';padding:40px;color:#444">휴모델 자료를 찾지 못했습니다.<br>OneDrive 의 <b>HuromHub/hutia_share/휴모델/휴모델.html</b> 이 이 PC 에 동기화돼 있어야 합니다.</body>`))
			return
		}
		http.ServeFile(w, r, p)
	})
}
