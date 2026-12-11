package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

type fakeTimeout struct{}

func (fakeTimeout) Error() string   { return "timeout" }
func (fakeTimeout) Timeout() bool   { return true }
func (fakeTimeout) Temporary() bool { return true }

func resetCache(t *testing.T) {
	os.Setenv("LOCALAPPDATA", t.TempDir())
	relMem = nil
}

func TestApiFailReasons(t *testing.T) {
	h := http.Header{}
	h.Set("X-RateLimit-Remaining", "0")
	h.Set("X-RateLimit-Reset", "1765420800")
	cases := []struct {
		res  *http.Response
		err  error
		want string
	}{
		{&http.Response{StatusCode: 403, Status: "403 Forbidden", Header: h}, nil, "한도"},
		{&http.Response{StatusCode: 429, Status: "429", Header: h}, nil, "풀립니다"},
		{&http.Response{StatusCode: 403, Status: "403 Forbidden", Header: http.Header{}}, nil, "막혔습니다"},
		{&http.Response{StatusCode: 500, Status: "500", Header: http.Header{}}, nil, "이상합니다"},
		{nil, fakeTimeout{}, "시간 초과"},
		{nil, errors.New("dial tcp: no such host"), "닿지 못했습니다"},
	}
	for _, c := range cases {
		if got := apiFail(c.res, c.err).Error(); !strings.Contains(got, c.want) {
			t.Errorf("want %q in %q", c.want, got)
		}
	}
}

func TestCacheAndDirect(t *testing.T) {
	resetCache(t)
	if as := directAsset("HuView"); as.Name != "HuView_Setup.exe" ||
		as.URL != "https://github.com/simjb23-oss/HuView/releases/latest/download/HuView_Setup.exe" {
		t.Fatalf("direct %+v", as)
	}
	// 저장한 목록이 있으면 그 파일 이름으로 바로 받기
	relPut("HuZip", relCache{Saved: time.Now().Add(-2 * time.Hour).Unix(), Rel: ghRelease{Tag: "v1.2", Assets: []ghAsset{{Name: "HuZip_1.2_Setup.exe"}}}})
	if as := directAsset("HuZip"); as.Name != "HuZip_1.2_Setup.exe" {
		t.Fatalf("cached name %+v", as)
	}
	// 파일에 남고 다시 읽힌다
	relMem = nil
	if c, ok := cachedRelease("HuZip"); !ok || c.Rel.Tag != "v1.2" {
		t.Fatalf("reload %+v %v", c, ok)
	}
	// 30분 안 것은 API 를 부르지 않고 쓴다
	relPut("HuPDF", relCache{Saved: time.Now().Unix(), Rel: ghRelease{Tag: "v9.9"}})
	if r, err := latestRelease("HuPDF"); err != nil || r.Tag != "v9.9" {
		t.Fatalf("fresh %v %v", r, err)
	}
	relPut("HuSearch", relCache{Saved: time.Now().Unix(), Soon: true})
	if _, err := latestRelease("HuSearch"); err != errNotReleased {
		t.Fatalf("soon %v", err)
	}
}

// 목록 API: GitHub 가 안 될 때 단추가 켜지는지(저장한 목록 · 바로 받기)
func TestStoreRowsOffline(t *testing.T) {
	resetCache(t)
	old := storeHTTP.Transport
	storeHTTP.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		h := http.Header{}
		h.Set("X-RateLimit-Remaining", "0")
		return &http.Response{StatusCode: 403, Status: "403 rate limit exceeded", Header: h, Body: http.NoBody}, nil
	})
	defer func() { storeHTTP.Transport = old }()
	relPut("HuZip", relCache{Saved: time.Now().Add(-3 * time.Hour).Unix(), Rel: ghRelease{Tag: "v1.2", Assets: []ghAsset{{Name: "HuZip_Setup.exe", Size: 5}}}})
	relPut("HuPrinter", relCache{Saved: time.Now().Add(-3 * time.Hour).Unix(), Soon: true})

	mux := http.NewServeMux()
	routesStore(func(p string, f http.HandlerFunc) { mux.HandleFunc(p, f) })
	for _, q := range []string{"/api/store?local=1", "/api/store"} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("GET", q, nil))
		var rows []map[string]any
		json.Unmarshal(rec.Body.Bytes(), &rows)
		by := map[string]map[string]any{}
		for _, r := range rows {
			by[r["repo"].(string)] = r
		}
		if by["HuZip"]["asset"] != "HuZip_Setup.exe" || by["HuZip"]["cached"] != true {
			t.Errorf("%s HuZip %v", q, by["HuZip"])
		}
		if by["HuPrinter"]["soon"] != true {
			t.Errorf("%s HuPrinter %v", q, by["HuPrinter"])
		}
		if q == "/api/store" {
			if by["HuView"]["asset"] != "HuView_Setup.exe" || by["HuView"]["direct"] != true || !strings.Contains(by["HuView"]["note"].(string), "한도") {
				t.Errorf("HuView %v", by["HuView"])
			}
			if !strings.Contains(by["HuZip"]["note"].(string), "지난번 목록") {
				t.Errorf("HuZip note %v", by["HuZip"])
			}
			if by["HuView"]["err"] != nil {
				t.Errorf("err 가 있으면 화면이 단추를 끈다 %v", by["HuView"])
			}
		}
	}
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// 진짜 GitHub: 한 번 묻고, 두 번째는 저장한 것(바로 받기 주소도 살아 있는지)
func TestLiveOnce(t *testing.T) {
	if os.Getenv("HU_LIVE") == "" {
		t.Skip("HU_LIVE=1 일 때만")
	}
	resetCache(t)
	r, err := latestRelease("HuView")
	if err != nil {
		t.Logf("API 실패(그대로 까닭 확인): %v", err)
		return
	}
	if _, ok := cachedRelease("HuView"); !ok {
		t.Fatal("저장 안 됨")
	}
	r2, err := latestRelease("HuView")
	if err != nil || r2.Tag != r.Tag {
		t.Fatal("두 번째가 저장본이 아님")
	}
	res, err := http.Head(directAsset("HuView").URL)
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("바로 받기 %v %v", res, err)
	}
	t.Logf("HuView %s · 바로 받기 200", r.Tag)
}
