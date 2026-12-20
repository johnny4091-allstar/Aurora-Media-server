; Inno Setup script: installs Aurora Requests (aurora-requests.exe) as an auto-start Windows
; service on port 2028 and opens that port in the firewall. It is a separate program from
; Aurora Media Server and can be installed on the same PC or another one.
#ifndef AppVersion
#define AppVersion "0.1.0"
#endif
[Setup]
AppName=Aurora Requests
AppVersion={#AppVersion}
DefaultDirName={autopf}\Aurora Requests
PrivilegesRequired=admin
OutputDir=..\dist
OutputBaseFilename=AuroraRequestsSetup
Compression=lzma2
DisableProgramGroupPage=yes
SetupIconFile=aurora.ico
UninstallDisplayIcon={app}\aurora-requests.exe
[Files]
Source: "..\dist\aurora-requests-windows-amd64.exe"; DestDir: "{app}"; DestName: "aurora-requests.exe"; Flags: ignoreversion
[INI]
Filename: "{autoprograms}\Aurora Requests.url"; Section: "InternetShortcut"; Key: "URL"; String: "http://localhost:2028"
[Run]
Filename: "{app}\aurora-requests.exe"; Parameters: "-service install"; Flags: runhidden; StatusMsg: "Installing service..."
Filename: "netsh"; Parameters: "advfirewall firewall delete rule name=""Aurora Requests"""; Flags: runhidden
Filename: "netsh"; Parameters: "advfirewall firewall add rule name=""Aurora Requests"" dir=in action=allow protocol=TCP localport=2028"; Flags: runhidden
Filename: "http://localhost:2028"; Flags: shellexec postinstall skipifsilent; Description: "Open Aurora Requests"
[UninstallRun]
Filename: "{app}\aurora-requests.exe"; Parameters: "-service uninstall"; Flags: runhidden
Filename: "netsh"; Parameters: "advfirewall firewall delete rule name=""Aurora Requests"""; Flags: runhidden
[UninstallDelete]
Type: files; Name: "{autoprograms}\Aurora Requests.url"
[Code]
// Stop a running service first so aurora-requests.exe can be replaced when updating.
function PrepareToInstall(var NeedsRestart: Boolean): String;
var
  rc: Integer;
begin
  Exec(ExpandConstant('{sys}\net.exe'), 'stop AuroraRequests', '', SW_HIDE, ewWaitUntilTerminated, rc);
  Result := '';
end;
