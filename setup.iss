; 휴런처 설치 마법사 (Inno Setup 6) — ISCC setup.iss
#define Ver "1.3"

[Setup]
AppId={{6E2B8C1A-7F4D-4B9E-9C3A-HULAUNCHER01}
AppName=휴런처
AppVersion={#Ver}
AppVerName=휴런처 {#Ver}
AppPublisher=휴롬
VersionInfoVersion={#Ver}.0.0
VersionInfoCompany=휴롬
VersionInfoDescription=휴런처 설치
DefaultDirName={localappdata}\Programs\HuLauncher
DefaultGroupName=휴런처
PrivilegesRequired=lowest
OutputDir=out
OutputBaseFilename=HuLauncher_Setup
SetupIconFile=tray.ico
UninstallDisplayIcon={app}\HuLauncher.exe
UninstallDisplayName=휴런처
WizardStyle=modern
Compression=lzma2
SolidCompression=yes
CloseApplications=force
DisableProgramGroupPage=yes

[Languages]
Name: "ko"; MessagesFile: "compiler:Languages\Korean.isl"

[Tasks]
Name: "desktopicon"; Description: "바탕화면에 바로가기 만들기"
Name: "autostart"; Description: "윈도우를 켜면 휴런처 자동 시작 (Alt+Space 로 부르기)"

[Files]
Source: "out\HuLauncher.exe"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{autoprograms}\휴런처"; Filename: "{app}\HuLauncher.exe"
Name: "{autodesktop}\휴런처"; Filename: "{app}\HuLauncher.exe"; Tasks: desktopicon

[Registry]
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueType: string; ValueName: "HuLauncher"; ValueData: """{app}\HuLauncher.exe"" --hidden"; Tasks: autostart; Flags: uninsdeletevalue
; 1.2 이전 판이 스스로 만든 지우기 항목은 정리한다
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Uninstall\HuLauncher"; Flags: deletekey

[InstallDelete]
Type: files; Name: "{userdesktop}\휴런처.lnk"

[Run]
Filename: "{app}\HuLauncher.exe"; Description: "휴런처 바로 실행"; Flags: nowait postinstall skipifsilent

[UninstallRun]
Filename: "{sys}\taskkill.exe"; Parameters: "/F /IM HuLauncher.exe"; Flags: runhidden; RunOnceId: "KillHuL"
