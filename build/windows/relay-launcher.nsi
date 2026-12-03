; Relay Launcher installer. The program file stays magpie.exe: the
; console helper and the update path look for that name. The Start
; menu shortcut is Relay Launcher. No admin rights.
; package-relay.sh passes -DROOT as the repository root.
!ifndef ROOT
  !define ROOT "."
!endif
Unicode True
Name "Relay Launcher"
OutFile "${ROOT}/dist/RelayLauncher-Setup.exe"
InstallDir "$LOCALAPPDATA\Relay Launcher"
RequestExecutionLevel user
ShowInstDetails show
ShowUninstDetails show

!include "MUI2.nsh"

!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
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
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\RelayLauncher" "DisplayVersion" "relay-dev"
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
