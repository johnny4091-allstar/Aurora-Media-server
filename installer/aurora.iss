; Inno Setup script: installs aurora.exe as an auto-start Windows service and opens the firewall port.
#ifndef AppVersion
#define AppVersion "0.1.0"
#endif
[Setup]
AppName=Aurora Media Server
AppVersion={#AppVersion}
DefaultDirName={autopf}\Aurora
PrivilegesRequired=admin
OutputDir=..\dist
OutputBaseFilename=AuroraSetup
Compression=lzma2
DisableProgramGroupPage=yes
SetupIconFile=aurora.ico
UninstallDisplayIcon={app}\aurora.exe
[Files]
Source: "..\dist\aurora-windows-amd64.exe"; DestDir: "{app}"; DestName: "aurora.exe"; Flags: ignoreversion
; ffmpeg + ffprobe (and their DLLs): Aurora looks for them next to aurora.exe.
Source: "..\dist\ffmpeg\*"; DestDir: "{app}"; Flags: ignoreversion
[Run]
Filename: "{app}\aurora.exe"; Parameters: "-service install"; Flags: runhidden; StatusMsg: "Installing service..."
Filename: "netsh"; Parameters: "advfirewall firewall delete rule name=""Aurora Media Server"""; Flags: runhidden
Filename: "netsh"; Parameters: "advfirewall firewall delete rule name=""Aurora DLNA discovery"""; Flags: runhidden
Filename: "netsh"; Parameters: "advfirewall firewall add rule name=""Aurora Media Server"" dir=in action=allow protocol=TCP localport=2026,2027"; Flags: runhidden
Filename: "netsh"; Parameters: "advfirewall firewall add rule name=""Aurora DLNA discovery"" dir=in action=allow protocol=UDP localport=1900"; Flags: runhidden
; Not in a silent install: a script waiting for the installer would also wait for the icon to close.
Filename: "{app}\AuroraTray.exe"; Flags: nowait runasoriginaluser skipifdoesntexist skipifsilent
Filename: "http://localhost:2026"; Flags: shellexec postinstall skipifsilent; Description: "Open Aurora"
[UninstallRun]
Filename: "{app}\aurora.exe"; Parameters: "-service uninstall"; Flags: runhidden
Filename: "netsh"; Parameters: "advfirewall firewall delete rule name=""Aurora Media Server"""; Flags: runhidden
Filename: "netsh"; Parameters: "advfirewall firewall delete rule name=""Aurora DLNA discovery"""; Flags: runhidden
[UninstallDelete]
Type: files; Name: "{app}\AuroraTray.exe"
Type: files; Name: "{app}\AuroraTray.exe.old"
[Code]
// Stop a running service first so aurora.exe can be replaced when installing over an older version.
function PrepareToInstall(var NeedsRestart: Boolean): String;
var
  rc: Integer;
begin
  Exec(ExpandConstant('{sys}\net.exe'), 'stop AuroraMediaServer', '', SW_HIDE, ewWaitUntilTerminated, rc);
  Exec(ExpandConstant('{sys}\taskkill.exe'), '/F /IM AuroraTray.exe', '', SW_HIDE, ewWaitUntilTerminated, rc);
  Result := '';
end;
