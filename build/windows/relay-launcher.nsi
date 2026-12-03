; Relay Launcher installer. The program file stays magpie.exe: the
; console helper and the update path look for that name. The Start
; menu shortcut is Relay Launcher. No admin rights.
; package-relay.sh passes -DROOT as the repository root.
!ifndef ROOT
  !define ROOT "."
!endif
Unicode True
!define MUI_ICON "${ROOT}/build/windows/relay-icon/installer.ico"
!define MUI_UNICON "${ROOT}/build/windows/relay-icon/installer.ico"
!define MUI_WELCOMEPAGE_TITLE "Relay Launcher"
!define MUI_WELCOMEPAGE_TEXT "Relay Launcher connects Codex, Claude Code and the other agents to one X6 relay key.$\r$\n$\r$\nIt installs for the current user, with a Start menu shortcut. The program file stays magpie.exe. Settings stay in %USERPROFILE%\.config\magpie.$\r$\n$\r$\nBuilt on magpie (MIT), © yetone."
!define MUI_FINISHPAGE_TITLE "Relay Launcher is installed"
!define MUI_FINISHPAGE_TEXT "Open Relay Launcher from the Start menu, paste your relay API key, and save. WebView2, which current Windows 11 includes, is required for the window."
!define MUI_FINISHPAGE_RUN "$INSTDIR\magpie.exe"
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

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"

Section "Relay Launcher"
  SetOutPath $INSTDIR
  File "${ROOT}/dist/relay/magpie.exe"
  File "${ROOT}/dist/relay/magpie.com"
  File "${ROOT}/dist/relay/README.txt"
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  CreateShortcut "$SMPROGRAMS\Relay Launcher.lnk" "$INSTDIR\magpie.exe" "" "$INSTDIR\magpie.exe" 0
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\RelayLauncher" "DisplayName" "Relay Launcher"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\RelayLauncher" "UninstallString" "$\"$INSTDIR\Uninstall.exe$\""
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\RelayLauncher" "DisplayVersion" "v0.1.0-relay"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\RelayLauncher" "Publisher" "magpie (MIT); Relay Launcher fork"
  WriteRegDWORD HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\RelayLauncher" "NoModify" 1
  WriteRegDWORD HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\RelayLauncher" "NoRepair" 1
SectionEnd

Section "Uninstall"
  Delete "$SMPROGRAMS\Relay Launcher.lnk"
  Delete "$INSTDIR\magpie.exe"
  Delete "$INSTDIR\magpie.com"
  Delete "$INSTDIR\README.txt"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
  DeleteRegKey HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\RelayLauncher"
SectionEnd
