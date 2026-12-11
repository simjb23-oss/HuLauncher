; 휴런처 설치 마법사 (Inno Setup 6) — ISCC setup.iss
#define Ver "1.7.10"

[Setup]
ShowLanguageDialog=auto
UsePreviousLanguage=no
AppId={{6E2B8C1A-7F4D-4B9E-9C3A-HULAUNCHER01}
AppName={cm:AppTitle}
AppVersion={#Ver}
AppVerName={cm:AppTitle} {#Ver}
AppPublisher=휴롬
VersionInfoVersion={#Ver}
VersionInfoCompany=휴롬
VersionInfoDescription=HuLauncher Setup
DefaultDirName={localappdata}\Programs\HuLauncher
DefaultGroupName=휴런처
PrivilegesRequired=lowest
OutputDir=out
OutputBaseFilename=HuLauncher_Setup
SetupIconFile=tray.ico
UninstallDisplayIcon={app}\HuLauncher.exe
UninstallDisplayName={cm:AppTitle}
WizardStyle=modern
Compression=lzma2
SolidCompression=yes
CloseApplications=no
DisableProgramGroupPage=yes

[Languages]
Name: "ko"; MessagesFile: "compiler:Languages\Korean.isl"
Name: "en"; MessagesFile: "compiler:Default.isl"
Name: "zh"; MessagesFile: "i18n\zh.isl"

[CustomMessages]
ko.AppTitle=휴런처
en.AppTitle=HuLauncher
zh.AppTitle=休启动器
ko.TaskDesktop=바탕화면에 바로가기 만들기
en.TaskDesktop=Create a desktop shortcut
zh.TaskDesktop=创建桌面快捷方式
ko.TaskAuto=윈도우를 켜면 휴런처 자동 시작 (Alt+Space 로 부르기)
en.TaskAuto=Start HuLauncher with Windows (open with Alt+Space)
zh.TaskAuto=开机自动启动休启动器（Alt+Space 打开）
ko.RunNow=휴런처 바로 실행
en.RunNow=Launch HuLauncher now
zh.RunNow=立即运行休启动器

[Tasks]
Name: "desktopicon"; Description: "{cm:TaskDesktop}"
Name: "autostart"; Description: "{cm:TaskAuto}"

[Files]
Source: "out\HuLauncher.exe"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{autoprograms}\{cm:AppTitle}"; Filename: "{app}\HuLauncher.exe"
Name: "{autodesktop}\{cm:AppTitle}"; Filename: "{app}\HuLauncher.exe"; Tasks: desktopicon

[Registry]
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueType: string; ValueName: "HuLauncher"; ValueData: """{app}\HuLauncher.exe"" --hidden"; Tasks: autostart; Flags: uninsdeletevalue
; 1.2 이전 판이 스스로 만든 지우기 항목은 정리한다
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Uninstall\HuLauncher"; Flags: deletekey

[InstallDelete]
Type: files; Name: "{userdesktop}\휴런처.lnk"

[Run]
Filename: "{app}\HuLauncher.exe"; Description: "{cm:RunNow}"; Flags: nowait postinstall skipifsilent
Filename: "{app}\HuLauncher.exe"; Parameters: "--hidden"; Flags: nowait runasoriginaluser; Check: IsAutoUpdate

[UninstallRun]
Filename: "{sys}\taskkill.exe"; Parameters: "/F /IM HuLauncher.exe"; Flags: runhidden; RunOnceId: "KillHuL"


[Code]
// 깔기 전에 옛 휴런처를 끈다(재시작 관리자가 엣지 창을 기다리며 멈추지 않게)
function PrepareToInstall(var NeedsRestart: Boolean): String;
var rc: Integer;
begin
  Exec(ExpandConstant('{sys}\taskkill.exe'), '/F /IM HuLauncher.exe', '', SW_HIDE, ewWaitUntilTerminated, rc);
  Sleep(500);
  Result := '';
end;

// 휴런처가 스스로 받은 새 판(/AUTOUPDATE)이면 설치 뒤 다시 켠다
function IsAutoUpdate: Boolean;
var i: Integer;
begin
  Result := False;
  for i := 1 to ParamCount do
    if CompareText(ParamStr(i), '/AUTOUPDATE') = 0 then Result := True;
end;
