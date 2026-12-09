package main

// 2묶음: 휴중복찾기 · 휴폴더정리 · 휴파일비교 · 휴사진정보(EXIF 지우기) · 휴글꼴보기
import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

func routes2(mux *http.ServeMux, api func(string, http.HandlerFunc)) {
	js := func(w http.ResponseWriter, v any) { json.NewEncoder(w).Encode(v) }
	body := func(r *http.Request, v any) { json.NewDecoder(r.Body).Decode(v) }
	api("/api/dupes", func(w http.ResponseWriter, r *http.Request) {
		js(w, dupes(r.URL.Query().Get("p")))
	})
	api("/api/trash", func(w http.ResponseWriter, r *http.Request) {
		var a struct{ Paths []string }
		body(r, &a)
		n, err := toRecycle(a.Paths)
		js(w, map[string]any{"done": n, "err": errS(err)})
	})
	api("/api/organize", func(w http.ResponseWriter, r *http.Request) {
		var a struct {
			Dir   string
			Apply bool
		}
		body(r, &a)
		js(w, organize(a.Dir, a.Apply))
	})
	api("/api/compare", func(w http.ResponseWriter, r *http.Request) {
		js(w, compareDirs(r.URL.Query().Get("a"), r.URL.Query().Get("b")))
	})
	api("/api/text", func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Query().Get("p")
		fi, err := os.Stat(p)
		if err != nil || fi.Size() > 5<<20 {
			js(w, map[string]any{"err": "읽을 수 없거나 5MB 보다 큽니다"})
			return
		}
		b, _ := os.ReadFile(p)
		js(w, map[string]any{"text": string(b)})
	})
	api("/api/stripexif", func(w http.ResponseWriter, r *http.Request) {
		var a struct{ Paths []string }
		body(r, &a)
		var out []string
		var errs []string
		for _, p := range a.Paths {
			o, err := stripExif(p)
			if err != nil {
				errs = append(errs, filepath.Base(p)+": "+err.Error())
			} else {
				out = append(out, o)
			}
		}
		js(w, map[string]any{"out": out, "err": strings.Join(errs, "\n")})
	})
	api("/api/fonts", func(w http.ResponseWriter, r *http.Request) {
		js(w, fontList())
	})
	api("/api/font", func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Query().Get("p")
		ext := strings.ToLower(filepath.Ext(p))
		if ext != ".ttf" && ext != ".otf" && ext != ".ttc" {
			http.Error(w, "글꼴만", 400)
			return
		}
		w.Header().Set("Content-Type", "font/ttf")
		f, err := os.Open(p)
		if err != nil {
			http.Error(w, err.Error(), 404)
			return
		}
		defer f.Close()
		io.Copy(w, f)
	})
}

// ── 휴중복찾기: 크기가 같은 것끼리만 해시를 떠서 같은 내용을 묶는다 ──
func dupes(root string) [][]Hit {
	bySize := map[int64][]Hit{}
	filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if p != root && skipDirs[strings.ToLower(d.Name())] {
				return filepath.SkipDir
			}
			return nil
		}
		fi, err := d.Info()
		if err != nil || fi.Size() < 1024 {
			return nil
		}
		bySize[fi.Size()] = append(bySize[fi.Size()], Hit{Name: d.Name(), Path: p, Size: fi.Size(), Mod: fi.ModTime().Unix()})
		return nil
	})
	var mu sync.Mutex
	byHash := map[string][]Hit{}
	var wg sync.WaitGroup
	sem := make(chan struct{}, 8)
	for _, hs := range bySize {
		if len(hs) < 2 {
			continue
		}
		for _, h := range hs {
			wg.Add(1)
			go func(h Hit) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				f, err := os.Open(h.Path)
				if err != nil {
					return
				}
				defer f.Close()
				s := sha256.New()
				io.Copy(s, f)
				k := hex.EncodeToString(s.Sum(nil))
				mu.Lock()
				byHash[k] = append(byHash[k], h)
				mu.Unlock()
			}(h)
		}
	}
	wg.Wait()
	out := [][]Hit{}
	for _, g := range byHash {
		if len(g) > 1 {
			sort.Slice(g, func(a, b int) bool { return g[a].Mod < g[b].Mod })
			out = append(out, g)
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[a][0].Size*int64(len(out[a])-1) > out[b][0].Size*int64(len(out[b])-1) })
	return out
}

// 지우기는 늘 휴지통으로(되살릴 수 있게)
func toRecycle(paths []string) (int, error) {
	if len(paths) == 0 {
		return 0, nil
	}
	var sb strings.Builder
	sb.WriteString(`Add-Type -AssemblyName Microsoft.VisualBasic;$n=0;`)
	for _, p := range paths {
		q := strings.ReplaceAll(p, "'", "''")
		sb.WriteString(`try{[Microsoft.VisualBasic.FileIO.FileSystem]::DeleteFile('` + q + `','OnlyErrorDialogs','SendToRecycleBin');$n++}catch{};`)
	}
	sb.WriteString(`$n`)
	r := psLines(sb.String())
	if len(r) == 0 {
		return 0, errors.New("휴지통으로 보내지 못했습니다")
	}
	n := 0
	for _, c := range r[len(r)-1] {
		if c >= '0' && c <= '9' {
			n = n*10 + int(c-'0')
		}
	}
	return n, nil
}

// ── 휴폴더정리: 종류별 하위 폴더로 옮긴다(미리 보기 후 적용) ──
var kinds = map[string][]string{
	"문서":   {".pdf", ".doc", ".docx", ".hwp", ".hwpx", ".txt", ".rtf", ".md"},
	"엑셀":   {".xls", ".xlsx", ".csv"},
	"발표":   {".ppt", ".pptx"},
	"사진":   {".jpg", ".jpeg", ".png", ".gif", ".webp", ".bmp", ".heic", ".svg"},
	"영상":   {".mp4", ".mov", ".avi", ".mkv", ".wmv"},
	"소리":   {".mp3", ".wav", ".m4a", ".flac"},
	"압축":   {".zip", ".7z", ".rar", ".tar", ".gz", ".alz", ".egg"},
	"설치파일": {".exe", ".msi"},
}

func kindOf(name string) string {
	e := strings.ToLower(filepath.Ext(name))
	for k, es := range kinds {
		for _, x := range es {
			if x == e {
				return k
			}
		}
	}
	return "기타"
}

func organize(dir string, apply bool) map[string]any {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return map[string]any{"err": err.Error()}
	}
	type mv struct {
		From string `json:"from"`
		To   string `json:"to"`
		Kind string `json:"kind"`
	}
	moves := []mv{}
	for _, e := range ents {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") || strings.HasSuffix(strings.ToLower(e.Name()), ".crdownload") || strings.HasSuffix(strings.ToLower(e.Name()), ".tmp") {
			continue
		}
		k := kindOf(e.Name())
		moves = append(moves, mv{filepath.Join(dir, e.Name()), filepath.Join(dir, k, e.Name()), k})
	}
	if !apply {
		return map[string]any{"moves": moves}
	}
	done := 0
	var errs []string
	for _, m := range moves {
		os.MkdirAll(filepath.Dir(m.To), 0o755)
		to := freeName(m.To)
		if err := os.Rename(m.From, to); err != nil {
			errs = append(errs, filepath.Base(m.From))
			continue
		}
		done++
	}
	return map[string]any{"done": done, "err": strings.Join(errs, ", ")}
}

// ── 휴파일비교(폴더): 이름 · 크기 · 내용으로 비교 ──
func compareDirs(a, b string) map[string]any {
	list := func(root string) map[string]Hit {
		m := map[string]Hit{}
		filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			fi, err := d.Info()
			if err != nil {
				return nil
			}
			rel, _ := filepath.Rel(root, p)
			m[strings.ToLower(rel)] = Hit{Name: rel, Path: p, Size: fi.Size(), Mod: fi.ModTime().Unix()}
			return nil
		})
		return m
	}
	A, B := list(a), list(b)
	same := func(x, y Hit) bool {
		if x.Size != y.Size {
			return false
		}
		fx, e1 := os.ReadFile(x.Path)
		fy, e2 := os.ReadFile(y.Path)
		return e1 == nil && e2 == nil && bytes.Equal(fx, fy)
	}
	type row struct {
		Name  string `json:"name"`
		State string `json:"state"` // onlyA onlyB diff same
		A     *Hit   `json:"a"`
		B     *Hit   `json:"b"`
	}
	rows := []row{}
	for k, x := range A {
		x := x
		if y, ok := B[k]; ok {
			y := y
			st := "diff"
			if same(x, y) {
				st = "same"
			}
			rows = append(rows, row{x.Name, st, &x, &y})
		} else {
			rows = append(rows, row{x.Name, "onlyA", &x, nil})
		}
	}
	for k, y := range B {
		y := y
		if _, ok := A[k]; !ok {
			rows = append(rows, row{y.Name, "onlyB", nil, &y})
		}
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Name < rows[j].Name })
	return map[string]any{"rows": rows}
}

// ── 휴사진정보: JPEG 의 APP1(EXIF · 위치) 덩어리만 빼서 화질 손실 없이 새 파일로 ──
func stripExif(p string) (string, error) {
	b, err := os.ReadFile(p)
	if err != nil {
		return "", err
	}
	if len(b) < 4 || b[0] != 0xFF || b[1] != 0xD8 {
		return "", errors.New("JPG 만 됩니다")
	}
	out := []byte{0xFF, 0xD8}
	i := 2
	for i+4 <= len(b) {
		if b[i] != 0xFF {
			return "", errors.New("JPG 구조를 읽지 못했습니다")
		}
		m := b[i+1]
		if m == 0xDA { // 그림 데이터 시작 → 나머지는 그대로
			out = append(out, b[i:]...)
			break
		}
		n := int(b[i+2])<<8 | int(b[i+3])
		if i+2+n > len(b) {
			return "", errors.New("JPG 가 깨져 있습니다")
		}
		if m != 0xE1 && m != 0xED { // APP1(EXIF·XMP) · APP13(IPTC) 빼기
			out = append(out, b[i:i+2+n]...)
		}
		i += 2 + n
	}
	o := freeName(strings.TrimSuffix(p, filepath.Ext(p)) + "_정보지움" + filepath.Ext(p))
	if err := os.WriteFile(o, out, 0o644); err != nil {
		return "", err
	}
	t := time.Now()
	os.Chtimes(o, t, t)
	return o, nil
}

// ── 휴글꼴보기 ──
func fontList() []Hit {
	dirs := []string{filepath.Join(os.Getenv("WINDIR"), "Fonts"), filepath.Join(os.Getenv("LOCALAPPDATA"), `Microsoft\Windows\Fonts`)}
	out := []Hit{}
	for _, d := range dirs {
		ents, _ := os.ReadDir(d)
		for _, e := range ents {
			x := strings.ToLower(filepath.Ext(e.Name()))
			if x == ".ttf" || x == ".otf" || x == ".ttc" {
				fi, err := e.Info()
				if err == nil {
					out = append(out, Hit{Name: e.Name(), Path: filepath.Join(d, e.Name()), Size: fi.Size()})
				}
			}
		}
	}
	sort.Slice(out, func(a, b int) bool { return strings.ToLower(out[a].Name) < strings.ToLower(out[b].Name) })
	return out
}
