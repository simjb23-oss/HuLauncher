# 휴런처 (HuLauncher)

Alt+Space 로 부르는 휴롬 사내용 업무 도구 모음입니다. 도구 22개가 들어 있습니다(찾기 · 복사기록 · 캡처 · 노트 · PDF · 사진 줄이기/자르기/배경지우기/워터마크 · 글자뽑기(OCR) · 이름바꾸기 · 중복찾기 · 폴더정리 등).

![홈](docs/home.png)

- 화면: Edge 앱 창(ui.html), 일: exe 가 127.0.0.1 에서 처리합니다(바깥 통신 없음, 아래 광고 띠를 누를 때만 휴롬 홈페이지를 엽니다).
- 빌드: `go build -ldflags "-s -w -H windowsgui" -o HuLauncher.exe .`
- 받기: [Releases](../../releases) 의 HuLauncher_Setup.exe 를 실행하면 설치됩니다(시작 메뉴 · 바탕화면 바로가기, 설정 > 앱 에서 제거). `--portable` 로 실행하면 설치 없이 씁니다.
- 포함 라이브러리: pdf-lib (MIT)
