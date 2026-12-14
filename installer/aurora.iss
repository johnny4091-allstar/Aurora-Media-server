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
[Files]
Source: "..\dist\aurora-windows-amd64.exe"; DestDir: "{app}"; DestName: "aurora.exe"; Flags: ignoreversion
[Run]
Filename: "{app}\aurora.exe"; Parameters: "-service install"; Flags: runhidden; StatusMsg: "Installing service..."
Filename: "netsh"; Parameters: "advfirewall firewall add rule name=""Aurora Media Server"" dir=in action=allow protocol=TCP localport=8096,8920"; Flags: runhidden
Filename: "netsh"; Parameters: "advfirewall firewall add rule name=""Aurora DLNA discovery"" dir=in action=allow protocol=UDP localport=1900"; Flags: runhidden
Filename: "http://localhost:8096"; Flags: shellexec postinstall skipifsilent; Description: "Open Aurora"
[UninstallRun]
Filename: "{app}\aurora.exe"; Parameters: "-service uninstall"; Flags: runhidden
Filename: "netsh"; Parameters: "advfirewall firewall delete rule name=""Aurora Media Server"""; Flags: runhidden
Filename: "netsh"; Parameters: "advfirewall firewall delete rule name=""Aurora DLNA discovery"""; Flags: runhidden
