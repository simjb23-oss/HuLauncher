<p align="center"><img src="icon.svg" width="96" alt="HuLauncher"></p>

<h1 align="center">HuLauncher</h1>

<p align="center"><a href="README.md">한국어</a> · <b>English</b> · <a href="README.zh.md">中文</a></p>

<p align="center">Hurom's everyday work toolkit — open it anywhere with <b>Alt + Space</b>.<br>
22 small utilities in one window. Works fully offline.</p>

<p align="center">
  <a href="../../releases/latest"><img src="https://img.shields.io/github/v/release/simjb23-oss/HuLauncher?label=download&color=78C500"></a>
  <img src="https://img.shields.io/badge/Windows-10%20%7C%2011-0078D4">
  <img src="https://img.shields.io/badge/internet-not%20required-4E8F00">
</p>

![HuLauncher home](docs/home.png)

## Install

1. Download `HuLauncher_Setup.exe` from [**Releases**](../../releases/latest).
2. Run it and follow the wizard — **Next → Install → Finish**. No admin rights needed.
3. Pick **한국어 · English · 中文** at the top-right of the window (defaults to your Windows language).
4. Press **Alt + Space** anywhere, or click the 🟢 icon in the taskbar notification area.

> Uninstall: **Settings › Apps › Installed apps › HuLauncher › Uninstall**
> If "Windows protected your PC" appears, click **More info → Run anyway** (in-house self-signed build).

## Tools (22)

| Group | Tool | What it does |
|---|---|---|
| **Find · Record** | 🔎 HuFind | Find files by name instantly |
| | 📋 HuClipboard | Remembers 300 copied texts — click to copy again |
| | 📝 HuNote | Notes · to-dos |
| | ⏱️ HuFocus | Focus timer |
| **Screen** | 📸 HuCapture | Screen capture |
| | 🎨 HuColor | Pick colors from the screen |
| | 🔳 HuQR | Make QR codes |
| | 🔤 HuFonts | Preview fonts |
| **Photo** | 🖼️ HuResize | Shrink photos |
| | ✂️ HuCrop | Crop to the same ratio · rotate |
| | 🔁 HuConvert | Convert image formats |
| | 🪄 HuCutout | Remove product-photo backgrounds (transparent PNG) |
| | 💧 HuWatermark | Add text to many photos |
| | 🧽 HuUnmark | Remove text · logos · mosaic |
| | 📍 HuPhotoInfo | Strip location · date from photos |
| | 🔍 HuOCR | Turn text in images into text |
| **Docs · Files** | 📄 HuPDF | PDF viewer · tabs · recent files |
| | 🏷️ HuRename | Batch rename |
| | ⚖️ HuCompare | Diff two files · folders |
| | 🧹 HuDupes | Find & delete duplicate files |
| | 🗂️ HuTidy | Auto-sort by type |
| | 💽 HuDiskUsage | Folder sizes |

## Privacy

- Everything runs on your PC (`127.0.0.1`). Files never leave it.
- The only outside link is the Hurom banner at the bottom, which opens the Hurom website.
- Settings and history are stored only in `%LOCALAPPDATA%\HuLauncher`.

## Build

```powershell
go build -ldflags "-s -w -H windowsgui" -o out\HuLauncher.exe .   # Go 1.26+
ISCC setup.iss                                                     # Inno Setup 6
python i18n\build.py                                               # apply translations to ui.html
```

Bundled library: [pdf-lib](https://github.com/Hopding/pdf-lib) (MIT)
