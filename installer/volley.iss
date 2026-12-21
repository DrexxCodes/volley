#ifndef AppVersion
  #define AppVersion "0.0.0"
#endif

[Setup]
AppId={{8F3A6C21-5B7D-4E9A-A1C4-2D6F0B9E7A53}
AppName=Volley
AppVersion={#AppVersion}
AppPublisher=Drexx Technologies
AppPublisherURL=https://github.com/DrexxCodes/volley
DefaultDirName={autopf}\Volley
DefaultGroupName=Volley
PrivilegesRequired=lowest
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
; Wails generates this from build\appicon.png (the Volley logo).
SetupIconFile=..\build\windows\icon.ico
OutputDir=..\dist
OutputBaseFilename=volley-{#AppVersion}-windows-amd64-setup
Compression=lzma2
SolidCompression=yes
CloseApplications=yes
UninstallDisplayIcon={app}\volley.exe

[Tasks]
Name: "desktopicon"; Description: "Create a desktop shortcut"; Flags: unchecked

[Files]
Source: "..\build\bin\volley.exe"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{group}\Volley"; Filename: "{app}\volley.exe"
Name: "{autodesktop}\Volley"; Filename: "{app}\volley.exe"; Tasks: desktopicon

[Run]
Filename: "{app}\volley.exe"; Description: "Launch Volley"; Flags: nowait postinstall
