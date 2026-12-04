; Relay Launcher installer. The program file is RelayLauncher.exe.
; RelayLauncher.com beside it runs that program from a terminal. The
; Start menu shortcut is Relay Launcher. No admin rights. Config stays
; in %USERPROFILE%\.config\relay-launcher.
; package-relay.sh passes -DROOT as the repository root.
!ifndef ROOT
  !define ROOT "."
!endif
Unicode True
!define MUI_ICON "${ROOT}/build/windows/relay-icon/installer.ico"
!define MUI_UNICON "${ROOT}/build/windows/relay-icon/installer.ico"
!define MUI_WELCOMEPAGE_TITLE "Relay Launcher"
!define MUI_WELCOMEPAGE_TEXT "Relay Launcher connects Codex, Claude Code and the other agents to one X6 account.$\r$\n$\r$\nIt installs for the current user, with a Start menu shortcut and a desktop shortcut. Settings stay in %USERPROFILE%\.config\relay-launcher. This build does not replace itself from an update feed.$\r$\n$\r$\nBuilt on magpie (MIT), © yetone."
!define MUI_FINISHPAGE_TITLE "Relay Launcher is installed"
!define MUI_FINISHPAGE_TEXT "Open Relay Launcher from the desktop or the Start menu, and log in with X6. WebView2, which current Windows 11 includes, is required for the window."
!define MUI_FINISHPAGE_RUN "$INSTDIR\RelayLauncher.exe"
!define MUI_FINISHPAGE_RUN_TEXT "Open Relay Launcher"
Name "Relay Launcher"
Caption "Relay Launcher setup"
BrandingText "Relay Launcher · built on magpie (MIT)"
OutFile "${ROOT}/dist/RelayLauncher-Setup.exe"
InstallDir "$LOCALAPPDATA\Relay Launcher"
RequestExecutionLevel user
ShowInstDetails show
ShowUninstDetails show

!include "MUI2.nsh"
!include "LogicLib.nsh"

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"

Section "Relay Launcher" SecProgram
  SectionIn RO
  SetOutPath $INSTDIR
  File "${ROOT}/dist/relay/RelayLauncher.exe"
  File "${ROOT}/dist/relay/RelayLauncher.com"
  File "${ROOT}/dist/relay/README.txt"
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  CreateShortcut "$SMPROGRAMS\Relay Launcher.lnk" "$INSTDIR\RelayLauncher.exe" "" "$INSTDIR\RelayLauncher.exe" 0
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\RelayLauncher" "DisplayName" "Relay Launcher"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\RelayLauncher" "UninstallString" "$\"$INSTDIR\Uninstall.exe$\""
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\RelayLauncher" "DisplayIcon" "$INSTDIR\RelayLauncher.exe"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\RelayLauncher" "DisplayVersion" "v0.1.12-relay"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\RelayLauncher" "Publisher" "x6.ai"
  WriteRegDWORD HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\RelayLauncher" "NoModify" 1
  WriteRegDWORD HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\RelayLauncher" "NoRepair" 1
SectionEnd

; Selected by default, so a silent install (/S) creates it too.
Section "Desktop shortcut" SecDesktop
  CreateDirectory "$DESKTOP"
  CreateShortcut "$DESKTOP\Relay Launcher.lnk" "$INSTDIR\RelayLauncher.exe" "" "$INSTDIR\RelayLauncher.exe" 0
SectionEnd

Section "Uninstall"
  ; Put agents back and delete this app's files while the program is still here.
  ; --yes is the full uninstall (upstream's default). --keep-data would leave them.
  IfFileExists "$INSTDIR\RelayLauncher.exe" 0 app_gone
    ExecWait '"$INSTDIR\RelayLauncher.exe" uninstall --yes'
  app_gone:
  Delete "$DESKTOP\Relay Launcher.lnk"
  Delete "$SMPROGRAMS\Relay Launcher.lnk"
  ; a previous build registered itself under magpie when this folder is that install
  ReadRegStr $0 HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\magpie" "InstallLocation"
  ${If} $0 == $INSTDIR
    Delete "$SMPROGRAMS\Magpie.lnk"
    DeleteRegKey HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\magpie"
    DeleteRegKey HKCU "Software\Microsoft\Windows\CurrentVersion\App Paths\magpie.exe"
  ${EndIf}
  DeleteRegKey HKCU "Software\Classes\relay-launcher"
  DeleteRegKey HKCU "Software\Microsoft\Windows\CurrentVersion\App Paths\RelayLauncher.exe"
  RMDir /r "$LOCALAPPDATA\relay-launcher"
  RMDir /r "$APPDATA\RelayLauncher.exe"
  Delete "$APPDATA\RelayLauncher.exe"
  RMDir /r "$PROFILE\.config\relay-launcher"
  Delete "$INSTDIR\RelayLauncher.exe"
  Delete "$INSTDIR\RelayLauncher.com"
  Delete "$INSTDIR\README.txt"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
  DeleteRegKey HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\RelayLauncher"
SectionEnd

!insertmacro MUI_FUNCTION_DESCRIPTION_BEGIN
  !insertmacro MUI_DESCRIPTION_TEXT ${SecProgram} "Relay Launcher, the Start menu shortcut, and the uninstaller."
  !insertmacro MUI_DESCRIPTION_TEXT ${SecDesktop} "Put a Relay Launcher shortcut on the desktop. It uses the X6 icon."
!insertmacro MUI_FUNCTION_DESCRIPTION_END
