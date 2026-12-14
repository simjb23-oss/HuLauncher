package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHumodelPage(t *testing.T) {
	mux := http.NewServeMux()
	routesHumodel(func(p string, f http.HandlerFunc) { mux.HandleFunc(p, f) })
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, httptest.NewRequest("GET", "/api/humodel/page", nil))
	if humodelPagePath() == "" {
		t.Skip("공유 폴더 없음")
	}
	if rr.Code != 200 || !strings.Contains(rr.Body.String(), "휴모델") || !strings.HasPrefix(rr.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("code=%d type=%s len=%d", rr.Code, rr.Header().Get("Content-Type"), rr.Body.Len())
	}
	t.Logf("ok %d bytes from %s", rr.Body.Len(), humodelPagePath())
}
