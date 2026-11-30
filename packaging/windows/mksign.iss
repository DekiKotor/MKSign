[Setup]
AppId=org.mksign.preview
AppName=MKSign Preview
AppVersion=0.1.0
DefaultDirName={localappdata}\Programs\MKSign Preview
DefaultGroupName=MKSign Preview
PrivilegesRequired=lowest
ArchitecturesAllowed=x64os
ArchitecturesInstallIn64BitMode=x64os
DisableProgramGroupPage=yes
Uninstallable=yes
OutputDir=..\..\dist\windows
OutputBaseFilename=MKSign-preview-setup-x86_64
Compression=lzma2
SolidCompression=yes

[Files]
Source: "..\..\dist\windows\MKSign-preview\*"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{userprograms}\MKSign Preview"; Filename: "{app}\mksign-gui.exe"
