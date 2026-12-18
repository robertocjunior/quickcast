#ifndef AppVersion
  #define AppVersion "0.2.0"
#endif

#ifndef OutputDir
  #define OutputDir "..\..\dist"
#endif

#ifndef SourceExe
  #define SourceExe "..\quickcast-agent.exe"
#endif

; Server preset on a fresh install. The user can change it on the
; "Servidor QuickCast" page. Override with /DDefaultServer=https://...
#ifndef DefaultServer
  #define DefaultServer "https://cast.rbcj.com.br"
#endif

[Setup]
AppId={{8F6C6C14-4C93-4A5A-9D8C-2A77D90E1B42}
AppName=QuickCast
AppVersion={#AppVersion}
AppPublisher=QuickCast
AppPublisherURL=https://github.com/robertocjunior/quickcast
DefaultDirName={localappdata}\QuickCast
DefaultGroupName=QuickCast
DisableProgramGroupPage=yes
PrivilegesRequired=lowest
PrivilegesRequiredOverridesAllowed=commandline
OutputDir={#OutputDir}
OutputBaseFilename=QuickCast-Setup-{#AppVersion}
SetupIconFile=quickcast.ico
UninstallDisplayIcon={app}\quickcast-agent.exe
Compression=lzma2/ultra64
SolidCompression=yes
WizardStyle=modern
CloseApplications=yes
RestartApplications=no
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible

[Languages]
Name: "brazilianportuguese"; MessagesFile: "compiler:Languages\BrazilianPortuguese.isl"
Name: "english"; MessagesFile: "compiler:Default.isl"

[Tasks]
Name: "autostart"; Description: "Iniciar o QuickCast automaticamente com o Windows (em segundo plano)"; GroupDescription: "Inicialização:"; Flags: checkedonce
Name: "desktopicon"; Description: "Criar atalho na Área de Trabalho"; GroupDescription: "Atalhos:"; Flags: unchecked

[Files]
Source: "{#SourceExe}"; DestDir: "{app}"; DestName: "quickcast-agent.exe"; Flags: ignoreversion

[Icons]
Name: "{autoprograms}\QuickCast"; Filename: "{app}\quickcast-agent.exe"; IconFilename: "{app}\quickcast-agent.exe"
Name: "{autodesktop}\QuickCast"; Filename: "{app}\quickcast-agent.exe"; IconFilename: "{app}\quickcast-agent.exe"; Tasks: desktopicon

[Registry]
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueType: string; ValueName: "QuickCast"; ValueData: """{app}\quickcast-agent.exe"" --background"; Flags: uninsdeletevalue; Tasks: autostart

[Run]
Filename: "{app}\quickcast-agent.exe"; Parameters: "--background"; Description: "Iniciar o QuickCast em segundo plano agora"; Flags: nowait postinstall skipifsilent

[Code]
var
  ServerPage: TInputQueryWizardPage;

procedure KillRunningAgent;
var
  ResultCode: Integer;
begin
  Exec('taskkill.exe', '/F /IM quickcast-agent.exe', '', SW_HIDE, ewWaitUntilTerminated, ResultCode);
end;

procedure InitializeWizard;
begin
  ServerPage := CreateInputQueryPage(
    wpSelectTasks,
    'Servidor QuickCast',
    'Endereço do servidor QuickCast.',
    'O padrão é o servidor público {#DefaultServer}. Se você tem a sua própria instalação, troque pelo seu domínio (ex: https://cast.seudominio.com). Dá para mudar depois clicando com o botão direito no ícone do QuickCast na bandeja do sistema.'
  );
  ServerPage.Add('Endereço DNS do servidor:', False);
  ServerPage.Values[0] := '{#DefaultServer}';
end;

function PrepareToInstall(var NeedsRestart: Boolean): String;
begin
  KillRunningAgent;
  Result := '';
end;

procedure CurStepChanged(CurStep: TSetupStep);
var
  ServerURL: String;
  ResultCode: Integer;
begin
  if CurStep = ssPostInstall then
  begin
    ServerURL := Trim(ServerPage.Values[0]);
    if ServerURL <> '' then
    begin
      Exec(
        ExpandConstant('{app}\quickcast-agent.exe'),
        '--configure-server "' + ServerURL + '"',
        '',
        SW_HIDE,
        ewWaitUntilTerminated,
        ResultCode
      );
    end;
  end;
end;

procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
begin
  if CurUninstallStep = usUninstall then
  begin
    KillRunningAgent;
  end;
end;
