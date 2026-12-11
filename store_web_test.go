package main

import (
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

// 1.7.10: API 를 부르지 않고 웹 주소(302 태그 + 파일 목록 조각)로 최신판을 읽는다
func TestWebRelease(t *testing.T) {
	resetCache(t)
	old := storeHTTP.Transport
	defer func() { storeHTTP.Transport = old }()
	api := 0
	storeHTTP.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		h := http.Header{}
		mk := func(code int, body string) (*http.Response, error) {
			return &http.Response{StatusCode: code, Status: http.StatusText(code), Header: h, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
		}
		switch {
		case r.URL.Host == "api.github.com":
			api++
			return mk(403, "")
		case strings.HasSuffix(r.URL.Path, "/HuTIA/releases/latest"):
			h.Set("Location", "https://github.com/simjb23-oss/HuTIA/releases/tag/v0.6")
			return mk(302, "")
		case strings.HasSuffix(r.URL.Path, "/HuSearch/releases/latest"):
			h.Set("Location", "https://github.com/simjb23-oss/HuSearch/releases")
			return mk(302, "")
		case strings.HasSuffix(r.URL.Path, "/expanded_assets/v0.6"):
			return mk(200, `<a href="/simjb23-oss/HuTIA/releases/download/v0.6/HuTIA_Setup_0.6.exe" rel="nofollow"><span>HuTIA_Setup_0.6.exe</span></a>
<span class="Truncate">sha256</span><span style="white-space: nowrap;">186 MB</span> <relative-time datetime="2026-12-11T05:00:00Z"></relative-time>
<a href="/simjb23-oss/HuTIA/archive/refs/tags/v0.6.zip">Source code</a>`)
		}
		return mk(404, "")
	})
	r, err := latestRelease("HuTIA")
	if err != nil || r.Tag != "v0.6" || len(r.Assets) != 1 {
		t.Fatalf("web %+v %v", r, err)
	}
	as := pickAsset(r)
	if as.Name != "HuTIA_Setup_0.6.exe" || as.URL != "https://github.com/simjb23-oss/HuTIA/releases/download/v0.6/HuTIA_Setup_0.6.exe" || !as.Approx || as.Size != 186<<20 || r.Pub == "" {
		t.Fatalf("asset %+v pub %q", as, r.Pub)
	}
	if _, err := latestRelease("HuSearch"); err != errNotReleased {
		t.Fatalf("no release %v", err)
	}
	if api != 0 {
		t.Fatalf("API 를 %d번 불렀다", api)
	}
}

func TestWebReleaseLive(t *testing.T) {
	if os.Getenv("HU_LIVE") == "" {
		t.Skip("HU_LIVE=1 일 때만")
	}
	for _, a := range storeApps {
		r, err := webRelease(a.Repo)
		if err != nil {
			t.Logf("%s: %v", a.Repo, err)
			continue
		}
		as := pickAsset(r)
		if as == nil {
			t.Errorf("%s %s: 받을 파일 없음", a.Repo, r.Tag)
			continue
		}
		t.Logf("%s %s %s %d %s", a.Repo, r.Tag, as.Name, as.Size>>20, r.Pub)
	}
}
