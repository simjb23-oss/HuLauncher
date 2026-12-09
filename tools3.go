package main

// 사진 묶음: 휴글자뽑기(윈도우 내장 OCR)
import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const ocrPS = `$ErrorActionPreference='Stop'
Add-Type -AssemblyName System.Runtime.WindowsRuntime
$at=([System.WindowsRuntimeSystemExtensions].GetMethods()|?{$_.Name -eq 'AsTask' -and $_.GetParameters().Count -eq 1 -and $_.GetParameters()[0].ParameterType.Name -eq 'IAsyncOperation` + "`" + `1'})[0]
function W($o,$t){$k=$at.MakeGenericMethod($t).Invoke($null,@($o));$k.Wait(-1)|Out-Null;$k.Result}
[Windows.Storage.StorageFile,Windows.Storage,ContentType=WindowsRuntime]|Out-Null
[Windows.Media.Ocr.OcrEngine,Windows.Foundation,ContentType=WindowsRuntime]|Out-Null
[Windows.Graphics.Imaging.BitmapDecoder,Windows.Graphics,ContentType=WindowsRuntime]|Out-Null
[Windows.Globalization.Language,Windows.Globalization,ContentType=WindowsRuntime]|Out-Null
$f=W ([Windows.Storage.StorageFile]::GetFileFromPathAsync($env:HU_OCR)) ([Windows.Storage.StorageFile])
$s=W ($f.OpenAsync([Windows.Storage.FileAccessMode]::Read)) ([Windows.Storage.Streams.IRandomAccessStream])
$d=W ([Windows.Graphics.Imaging.BitmapDecoder]::CreateAsync($s)) ([Windows.Graphics.Imaging.BitmapDecoder])
$b=W ($d.GetSoftwareBitmapAsync()) ([Windows.Graphics.Imaging.SoftwareBitmap])
$e=$null;if($env:HU_LANG){$e=[Windows.Media.Ocr.OcrEngine]::TryCreateFromLanguage([Windows.Globalization.Language]::new($env:HU_LANG))}
if(!$e){$e=[Windows.Media.Ocr.OcrEngine]::TryCreateFromUserProfileLanguages()}
if(!$e){'!ERR 이 PC 에 글자 읽기 언어팩이 없습니다';exit}
'!LANG '+$e.RecognizerLanguage.DisplayName
$r=W ($e.RecognizeAsync($b)) ([Windows.Media.Ocr.OcrResult])
foreach($l in $r.Lines){$l.Text}`

func ocr(path, lang string) map[string]any {
	c := exec.Command("powershell.exe", "-NoProfile", "-STA", "-Command", "[Console]::OutputEncoding=[Text.Encoding]::UTF8;"+ocrPS)
	c.Env = append(os.Environ(), "HU_OCR="+path, "HU_LANG="+lang)
	hide(c)
	b, err := c.CombinedOutput()
	res := map[string]any{}
	var lines []string
	for _, l := range strings.Split(strings.ReplaceAll(string(b), "\r", ""), "\n") {
		switch {
		case strings.HasPrefix(l, "!ERR "):
			res["err"] = l[5:]
		case strings.HasPrefix(l, "!LANG "):
			res["lang"] = l[6:]
		default:
			lines = append(lines, l)
		}
	}
	txt := strings.TrimSpace(strings.Join(lines, "\n"))
	if err != nil && res["err"] == nil {
		res["err"] = "읽지 못했습니다: " + firstLine(txt)
		txt = ""
	}
	// 한국어 OCR 은 글자마다 띄어 쓰는 일이 있어 한 글자 덩어리를 붙인다
	res["text"] = joinHangul(txt)
	return res
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i > 0 {
		return s[:i]
	}
	return s
}

func joinHangul(s string) string {
	isH := func(r rune) bool { return r >= 0xAC00 && r <= 0xD7A3 }
	var out []string
	for _, ln := range strings.Split(s, "\n") {
		w := strings.Fields(ln)
		single := 0
		for _, x := range w {
			if r := []rune(x); len(r) == 1 && isH(r[0]) {
				single++
			}
		}
		if len(w) > 3 && single*10 > len(w)*7 { // 대부분이 한 글자씩 떨어져 있으면 붙이기
			ln = strings.Join(w, "")
		}
		out = append(out, ln)
	}
	return strings.Join(out, "\n")
}

func routes3(mux *http.ServeMux, api func(string, http.HandlerFunc)) {
	api("/api/ocr", func(w http.ResponseWriter, r *http.Request) {
		var a struct{ Path, Data, Lang string }
		json.NewDecoder(r.Body).Decode(&a)
		p := a.Path
		if a.Data != "" { // 붙여 넣은 그림은 잠깐 파일로
			i := strings.Index(a.Data, ",")
			b, err := base64.StdEncoding.DecodeString(a.Data[i+1:])
			if err != nil {
				json.NewEncoder(w).Encode(map[string]any{"err": "그림을 읽지 못했습니다"})
				return
			}
			p = filepath.Join(os.TempDir(), "hu-ocr.png")
			os.WriteFile(p, b, 0o600)
			defer os.Remove(p)
		}
		json.NewEncoder(w).Encode(ocr(p, a.Lang))
	})
}
