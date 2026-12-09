<p align="center"><img src="icon.svg" width="96" alt="HuLauncher"></p>

<h1 align="center">HuLauncher</h1>

<p align="center"><a href="README.md">한국어</a> · <b>English</b> · <a href="README.zh.md">中文</a></p>

<p align="center">Hurom's in-house work toolkit — open it anywhere with <b>Alt + Space</b>.<br>
22 handy tools in one window, plus one-click install of every Hurom app from GitHub.</p>

<p align="center">
  <a href="../../releases/latest"><img src="https://img.shields.io/github/v/release/simjb23-oss/HuLauncher?label=download&color=78C500"></a>
  <img src="https://img.shields.io/badge/Windows-10%20%7C%2011-0078D4">
  <img src="https://img.shields.io/badge/offline-yes-4E8F00">
</p>

## Download & install

1. Download `HuLauncher_Setup.exe` from [**Releases**](../../releases/latest).
2. Run it — the setup wizard opens: **Next → Install → Finish**. No admin rights needed.
3. Press **Alt + Space** anywhere, or click the 🟢 icon in the taskbar tray.

> Uninstall: **Settings › Apps › Installed apps › HuLauncher › Uninstall**
> If "Windows protected your PC" appears, click **More info → Run anyway** (in-house signature).

## ⬇️ HuStore — get Hurom apps

Inside HuLauncher, **HuStore** downloads the **latest GitHub release** of each Hurom app and opens its installer.

| App | What it does | Repo |
|---|---|---|
| 🟢 HuLauncher | Alt+Space work toolkit | [HuLauncher](https://github.com/simjb23-oss/HuLauncher/releases/latest) |
| 🖼️ HuView | Photo & 3D drawing viewer | [HuView](https://github.com/simjb23-oss/HuView/releases/latest) |
| 🗜️ HuZip | Zip & unzip (7z · zip · rar) | [HuZip](https://github.com/simjb23-oss/HuZip/releases/latest) |

## 🌐 Languages

Korean · English · Chinese — follows your Windows display language; switch any time at the top right. The installer is trilingual too.

## Tools (22)

| Group | Tool | What it does |
|---|---|---|
| **Find & keep** | 🔎 HuFind | Find files by name instantly |
| | 📋 HuClipboard | Remembers 300 copied items |
| | 📝 HuNote | Notes · to-dos |
| | ⏱️ HuFocus | Focus timer |
| **Screen** | 📸 HuCapture | Screen capture |
| | 🎨 HuColor | Pick colors from the screen |
| | 🔳 HuQR | Make QR codes |
| | 🔤 HuFonts | Font preview |
| **Photo** | 🖼️ HuResize | Resize photos |
| | ✂️ HuCrop | Crop · rotate to the same ratio |
| | 🔁 HuConvert | Convert image formats |
| | 🪄 HuCutout | Remove product-photo background (transparent PNG) |
| | 💧 HuWatermark | Add text to many photos |
| | 🧽 HuUnmark | Remove text · logos, mosaic |
| | 📍 HuPhotoInfo | Strip location · date from photos |
| | 🔍 HuOCR | Turn text in images into text |
| **Docs & files** | 📄 HuPDF | PDF viewer with tabs |
| | 🏷️ HuRename | Batch rename |
| | ⚖️ HuCompare | Diff two files · folders |
| | 🧹 HuDupes | Find & delete duplicates |
| | 🗂️ HuTidy | Auto-sort by type |
| | 💽 HuDiskUsage | Folder sizes |

## Privacy

Everything runs locally on `127.0.0.1`; your files never leave the PC. The only network use is HuStore (GitHub) and the Hurom banner link.

## Build

```powershell
python i18n/build.py                                   # put translations into ui.html
go build -ldflags "-s -w -H windowsgui" -o out\HuLauncher.exe .
ISCC setup.iss                                         # → out\HuLauncher_Setup.exe
```

Bundled: [pdf-lib](https://github.com/Hopding/pdf-lib) (MIT)
