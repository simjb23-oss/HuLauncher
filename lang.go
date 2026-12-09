package main

// 프로그램 쪽 글(알림 창 · 트레이 메뉴) 번역. 윈도우 표시 언어가 한국어가 아니면 영어, 중국어면 중국어.

import (
	_ "embed"
	"encoding/json"
	"sort"
	"strings"
)

//go:embed i18n/godict.json
var goDictRaw []byte

var (
	uiLang   = sysLang()
	goDict   map[string]map[string]string
	goDictKs []string
)

func sysLang() string {
	r, _, _ := kernel.NewProc("GetUserDefaultUILanguage").Call()
	switch r & 0x3ff {
	case 0x12:
		return "ko"
	case 0x04:
		return "zh"
	}
	return "en"
}

// T 는 한국어 글을 지금 언어로 바꾼다(없는 조각은 그대로)
func T(s string) string {
	if uiLang == "ko" {
		return s
	}
	if goDict == nil {
		json.Unmarshal(goDictRaw, &goDict)
		for k := range goDict {
			goDictKs = append(goDictKs, k)
		}
		sort.Slice(goDictKs, func(i, j int) bool { return len(goDictKs[i]) > len(goDictKs[j]) })
	}
	if v, ok := goDict[s][uiLang]; ok {
		return v
	}
	for _, k := range goDictKs {
		if strings.Contains(s, k) {
			s = strings.ReplaceAll(s, k, goDict[k][uiLang])
		}
	}
	return s
}
