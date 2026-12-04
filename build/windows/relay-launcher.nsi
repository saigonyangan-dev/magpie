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
!define MUI_FINISHPAGE_TEXT "Open Relay Launcher from the desktop or the Start menu, and log in with X6."
!define MUI_FINISHPAGE_RUN "$INSTDIR\RelayLauncher.exe"
!define MUI_FINISHPAGE_RUN_TEXT "Open Relay Launcher"
Name "Relay Launcher"
Caption "Relay Launcher setup"
BrandingText "Relay Launcher · built on magpie (MIT)"
!ifdef OFFLINE
  OutFile "${ROOT}/dist/RelayLauncher-Setup-Offline.exe"
!else
  OutFile "${ROOT}/dist/RelayLauncher-Setup.exe"
!endif
InstallDir "$LOCALAPPDATA\Relay Launcher"
RequestExecutionLevel user
ShowInstDetails show
ShowUninstDetails show

!include "MUI2.nsh"
!include "LogicLib.nsh"
!include "x64.nsh"

; Evergreen WebView2 client guid. A non-empty pv other than 0.0.0.0 means
; the runtime is installed (same rule as gui.webView2PVInstalled).
!define WV2_GUID "{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}"
!define WV2_EXE "MicrosoftEdgeWebView2RuntimeInstallerX64.exe"
!define WV2_BOOT "https://go.microsoft.com/fwlink/p/?LinkId=2124703"
!define WV2_BOOT_EXE "MicrosoftEdgeWebview2Setup.exe"

; $0 is a pv value. Sets $1 to yes when it counts as installed.
Function WebView2PVGood
  StrCpy $1 "no"
  ${If} $0 != ""
  ${AndIf} $0 != "0.0.0.0"
    StrCpy $1 "yes"
  ${EndIf}
FunctionEnd

; Pushes "yes" when any of the documented keys has a real pv.
Function WebView2Read
  ReadRegStr $0 HKLM "SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\${WV2_GUID}" "pv"
  Call WebView2PVGood
  ${If} $1 == "yes"
    StrCpy $R2 "yes"
  ${EndIf}
  ReadRegStr $0 HKLM "Software\Microsoft\EdgeUpdate\Clients\${WV2_GUID}" "pv"
  Call WebView2PVGood
  ${If} $1 == "yes"
    StrCpy $R2 "yes"
  ${EndIf}
  ReadRegStr $0 HKCU "Software\Microsoft\EdgeUpdate\Clients\${WV2_GUID}" "pv"
  Call WebView2PVGood
  ${If} $1 == "yes"
    StrCpy $R2 "yes"
  ${EndIf}
FunctionEnd

Function WebView2Installed
  Push $0
  Push $1
  Push $R2
  StrCpy $R2 "no"
  SetRegView 64
  Call WebView2Read
  SetRegView 32
  Call WebView2Read
  SetRegView lastused
  StrCpy $0 $R2
  Pop $R2
  Pop $1
  Exch $0
FunctionEnd

Function WaitForWebView2
  Push $0
  Push $9
  StrCpy $9 0
  wv2_wait:
    Call WebView2Installed
    Pop $0
    ${If} $0 == "yes"
      Goto wv2_wait_done
    ${EndIf}
    IntOp $9 $9 + 1
    ${If} $9 > 150
      Goto wv2_wait_done
    ${EndIf}
    Sleep 2000
    Goto wv2_wait
  wv2_wait_done:
  Pop $9
  Pop $0
FunctionEnd

; Installs the bundled Evergreen Standalone x64 runtime when it is missing.
; Already installed: skip. This process elevated: /silent /install with no
; extra prompt. Otherwise one UAC prompt for the runtime only. Failure stops
; setup before Relay Launcher is copied, with a message. WebView2 is not
; removed by the uninstaller.
Function EnsureWebView2
  Call WebView2Installed
  Pop $0
  ${If} $0 == "yes"
    DetailPrint "WebView2 runtime is already installed."
    Return
  ${EndIf}
  DetailPrint "Installing WebView2 runtime…"
  InitPluginsDir
  SetOutPath $PLUGINSDIR
  !ifdef OFFLINE
    File "${ROOT}/dist/relay/${WV2_EXE}"
    StrCpy $3 "$PLUGINSDIR\${WV2_EXE}"
  !else
    DetailPrint "Downloading WebView2 runtime…"
    StrCpy $3 "$PLUGINSDIR\${WV2_BOOT_EXE}"
    nsExec::ExecToStack 'curl.exe -fsSL -L --retry 2 -o "$PLUGINSDIR\${WV2_BOOT_EXE}" "${WV2_BOOT}"'
    Pop $2
    Pop $4
    ${If} $2 != 0
      Goto wv2_dl_fail
    ${EndIf}
    IfFileExists "$3" wv2_dl_ok wv2_dl_fail
    wv2_dl_fail:
      MessageBox MB_OK|MB_ICONEXCLAMATION "Relay Launcher could not download Microsoft Edge WebView2. This setup needs a network connection to Microsoft.$\r$\n$\r$\nUse RelayLauncher-Setup-Offline.exe when the computer is offline or cannot reach Microsoft. Relay Launcher was not installed."
      Abort
    wv2_dl_ok:
  !endif
  UserInfo::GetAccountType
  Pop $1
  ${If} $1 == "admin"
  ${OrIf} $1 == "Admin"
    ExecWait '"$3" /silent /install' $2
    ${If} $2 == 0
    ${OrIf} $2 == 3010
      Return
    ${EndIf}
  ${EndIf}
  DetailPrint "Installing WebView2 runtime… asking Windows for permission"
  ExecShell "runas" "$3" "/silent /install"
  Call WaitForWebView2
  Call WebView2Installed
  Pop $0
  ${If} $0 != "yes"
    MessageBox MB_OK|MB_ICONEXCLAMATION "Relay Launcher's window needs Microsoft Edge WebView2 Runtime. Installing it did not finish.$\r$\n$\r$\nIf Windows asked for permission and it was declined, approve it and run this setup again. Relay Launcher was not installed."
    Abort
  ${EndIf}
FunctionEnd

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
  Call EnsureWebView2
  SetOutPath $INSTDIR
  File "${ROOT}/dist/relay/RelayLauncher.exe"
  File "${ROOT}/dist/relay/RelayLauncher.com"
  File "${ROOT}/dist/relay/README.txt"
  File "${ROOT}/dist/relay/relay-rules.json"
  File "${ROOT}/dist/relay/relay-rules.json.sig"
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  CreateShortcut "$SMPROGRAMS\Relay Launcher.lnk" "$INSTDIR\RelayLauncher.exe" "" "$INSTDIR\RelayLauncher.exe" 0
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\RelayLauncher" "DisplayName" "Relay Launcher"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\RelayLauncher" "UninstallString" "$\"$INSTDIR\Uninstall.exe$\""
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\RelayLauncher" "DisplayIcon" "$INSTDIR\RelayLauncher.exe"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\RelayLauncher" "DisplayVersion" "v0.1.14-relay"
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
  Delete "$INSTDIR\relay-rules.json"
  Delete "$INSTDIR\relay-rules.json.sig"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
  DeleteRegKey HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\RelayLauncher"
SectionEnd

!insertmacro MUI_FUNCTION_DESCRIPTION_BEGIN
  !insertmacro MUI_DESCRIPTION_TEXT ${SecProgram} "Relay Launcher, the Start menu shortcut, and the uninstaller."
  !insertmacro MUI_DESCRIPTION_TEXT ${SecDesktop} "Put a Relay Launcher shortcut on the desktop. It uses the X6 icon."
!insertmacro MUI_FUNCTION_DESCRIPTION_END
