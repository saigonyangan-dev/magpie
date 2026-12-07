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
; Page copy is a LangString. NSIS picks SimpChinese or TradChinese when
; Windows is any Chinese, and English otherwise (English is the fallback).
!define MUI_WELCOMEPAGE_TITLE "$(RL_WELCOME_TITLE)"
!define MUI_WELCOMEPAGE_TEXT "$(RL_WELCOME_TEXT)"
!define MUI_FINISHPAGE_TITLE "$(RL_FINISH_TITLE)"
!define MUI_FINISHPAGE_TEXT "$(RL_FINISH_TEXT)"
!define MUI_FINISHPAGE_RUN "$INSTDIR\RelayLauncher.exe"
!define MUI_FINISHPAGE_RUN_TEXT "$(RL_FINISH_RUN)"
Name "Relay Launcher"
Caption "$(RL_CAPTION)"
BrandingText "$(RL_BRAND)"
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

; $0 is a file. Sets $1 to its length in bytes, 0 when it cannot be read.
Function FileBytes
  Push $2
  ClearErrors
  FileOpen $2 $0 r
  IfErrors 0 +4
    StrCpy $1 0
    Pop $2
    Return
  FileSeek $2 0 END $1
  FileClose $2
  Pop $2
FunctionEnd

; Installs the Evergreen runtime when it is missing. Already installed:
; skip. An elevated setup runs the bootstrapper with no extra prompt.
; Otherwise one UAC prompt. The bootstrapper can exit 0 before EdgeUpdate
; has written the runtime's pv, so setup always waits until that value is
; a real version. Until then the window opens blank. Failure stops setup
; before Relay Launcher is copied. WebView2 is not removed on uninstall.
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
    nsExec::ExecToStack 'curl.exe -fsSL -L --retry 2 -o "$3" "${WV2_BOOT}"'
    Pop $2
    Pop $4
    ${If} $2 != 0
      DetailPrint "curl could not download WebView2; trying PowerShell."
      nsExec::ExecToStack 'powershell.exe -NoProfile -ExecutionPolicy Bypass -Command "try { Invoke-WebRequest -UseBasicParsing -Uri ''${WV2_BOOT}'' -OutFile ''$3''; exit 0 } catch { exit 1 }"'
      Pop $2
      Pop $4
    ${EndIf}
    ${If} $2 != 0
      Goto wv2_dl_fail
    ${EndIf}
    IfFileExists "$3" 0 wv2_dl_fail
    Push $0
    StrCpy $0 "$3"
    Call FileBytes
    ${If} $1 < 100000
      Pop $0
      Goto wv2_dl_fail
    ${EndIf}
    Pop $0
    Goto wv2_dl_ok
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
  ${Else}
    DetailPrint "$(RL_WV2_ASK)"
    ExecShell "runas" "$3" "/silent /install"
  ${EndIf}
  Call WaitForWebView2
  Call WebView2Installed
  Pop $0
  ${If} $0 != "yes"
    MessageBox MB_OK|MB_ICONEXCLAMATION "$(RL_WV2_FAIL)"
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
!insertmacro MUI_LANGUAGE "SimpChinese"
!insertmacro MUI_LANGUAGE "TradChinese"

LangString RL_WELCOME_TITLE ${LANG_ENGLISH} "Relay Launcher"
LangString RL_WELCOME_TITLE ${LANG_SIMPCHINESE} "Relay Launcher"
LangString RL_WELCOME_TITLE ${LANG_TRADCHINESE} "Relay Launcher"
LangString RL_WELCOME_TEXT ${LANG_ENGLISH} "Relay Launcher connects Codex, Claude Code and the other agents to one X6 account.$\r$\n$\r$\nIt installs for the current user, with a Start menu shortcut and a desktop shortcut. Settings stay in %USERPROFILE%\.config\relay-launcher. This build does not replace itself from an update feed.$\r$\n$\r$\nBuilt on magpie (MIT), © yetone."
LangString RL_WELCOME_TEXT ${LANG_SIMPCHINESE} "Relay Launcher 把 Codex、Claude Code 和其他 agent 接到同一个 X6 账户。$\r$\n$\r$\n为当前用户安装，并创建开始菜单和桌面快捷方式。设置保存在 %USERPROFILE%\.config\relay-launcher。此版本不会从更新源自行替换。$\r$\n$\r$\n基于 magpie（MIT），© yetone。"
LangString RL_WELCOME_TEXT ${LANG_TRADCHINESE} "Relay Launcher 把 Codex、Claude Code 和其他 agent 接到同一個 X6 帳戶。$\r$\n$\r$\n為目前使用者安裝，並建立開始功能表和桌面捷徑。設定保存在 %USERPROFILE%\.config\relay-launcher。此版本不會從更新來源自行替換。$\r$\n$\r$\n基於 magpie（MIT），© yetone。"
LangString RL_FINISH_TITLE ${LANG_ENGLISH} "Relay Launcher is installed"
LangString RL_FINISH_TITLE ${LANG_SIMPCHINESE} "Relay Launcher 已安装"
LangString RL_FINISH_TITLE ${LANG_TRADCHINESE} "Relay Launcher 已安裝"
LangString RL_FINISH_TEXT ${LANG_ENGLISH} "Open Relay Launcher from the desktop or the Start menu, and log in with X6."
LangString RL_FINISH_TEXT ${LANG_SIMPCHINESE} "从桌面或开始菜单打开 Relay Launcher，并用 X6 登录。"
LangString RL_FINISH_TEXT ${LANG_TRADCHINESE} "從桌面或開始功能表打開 Relay Launcher，並用 X6 登入。"
LangString RL_FINISH_RUN ${LANG_ENGLISH} "Open Relay Launcher"
LangString RL_FINISH_RUN ${LANG_SIMPCHINESE} "打开 Relay Launcher"
LangString RL_FINISH_RUN ${LANG_TRADCHINESE} "打開 Relay Launcher"
LangString RL_CAPTION ${LANG_ENGLISH} "Relay Launcher setup"
LangString RL_CAPTION ${LANG_SIMPCHINESE} "Relay Launcher 安装程序"
LangString RL_CAPTION ${LANG_TRADCHINESE} "Relay Launcher 安裝程式"
LangString RL_BRAND ${LANG_ENGLISH} "Relay Launcher · built on magpie (MIT)"
LangString RL_BRAND ${LANG_SIMPCHINESE} "Relay Launcher · 基于 magpie（MIT）"
LangString RL_BRAND ${LANG_TRADCHINESE} "Relay Launcher · 基於 magpie（MIT）"
LangString RL_WV2_ASK ${LANG_ENGLISH} "Installing WebView2 runtime… asking Windows for permission"
LangString RL_WV2_ASK ${LANG_SIMPCHINESE} "正在安装 WebView2 运行时… 正在向 Windows 请求权限"
LangString RL_WV2_ASK ${LANG_TRADCHINESE} "正在安裝 WebView2 執行階段… 正在向 Windows 要求權限"
LangString RL_WV2_FAIL ${LANG_ENGLISH} "Relay Launcher's window needs Microsoft Edge WebView2 Runtime. Installing it did not finish.$\r$\n$\r$\nIf Windows asked for permission and it was declined, approve it and run this setup again. Relay Launcher was not installed."
LangString RL_WV2_FAIL ${LANG_SIMPCHINESE} "Relay Launcher 的窗口需要 Microsoft Edge WebView2 运行时。安装没有完成。$\r$\n$\r$\n如果 Windows 请求权限时被拒绝，请允许后重新运行安装程序。Relay Launcher 没有安装。"
LangString RL_WV2_FAIL ${LANG_TRADCHINESE} "Relay Launcher 的視窗需要 Microsoft Edge WebView2 執行階段。安裝沒有完成。$\r$\n$\r$\n如果 Windows 要求權限時被拒絕，請允許後重新執行安裝程式。Relay Launcher 沒有安裝。"
LangString RL_SEC_APP ${LANG_ENGLISH} "Relay Launcher"
LangString RL_SEC_APP ${LANG_SIMPCHINESE} "Relay Launcher"
LangString RL_SEC_APP ${LANG_TRADCHINESE} "Relay Launcher"
LangString RL_SEC_APP_DESC ${LANG_ENGLISH} "Relay Launcher, the Start menu shortcut, and the uninstaller."
LangString RL_SEC_APP_DESC ${LANG_SIMPCHINESE} "Relay Launcher、开始菜单快捷方式和卸载程序。"
LangString RL_SEC_APP_DESC ${LANG_TRADCHINESE} "Relay Launcher、開始功能表捷徑和解除安裝程式。"
LangString RL_SEC_DESK ${LANG_ENGLISH} "Desktop shortcut"
LangString RL_SEC_DESK ${LANG_SIMPCHINESE} "桌面快捷方式"
LangString RL_SEC_DESK ${LANG_TRADCHINESE} "桌面捷徑"
LangString RL_SEC_DESK_DESC ${LANG_ENGLISH} "Put a Relay Launcher shortcut on the desktop. It uses the X6 icon."
LangString RL_SEC_DESK_DESC ${LANG_SIMPCHINESE} "在桌面放一个 Relay Launcher 快捷方式，使用 X6 图标。"
LangString RL_SEC_DESK_DESC ${LANG_TRADCHINESE} "在桌面放一個 Relay Launcher 捷徑，使用 X6 圖示。"

; Windows UI language, not the region. LANG_CHINESE is 4. Traditional
; sublanguages are Taiwan (1), Hong Kong (3) and Macau (5). Every other
; Chinese sublanguage, including Simplified and Singapore, is Simplified.
; Anything that is not Chinese is English.
Function .onInit
  Call RelayPickLanguage
FunctionEnd

Function un.onInit
  Call un.RelayPickLanguage
FunctionEnd

Function RelayPickLanguage
  System::Call 'kernel32::GetUserDefaultUILanguage() i .r0'
  IntOp $1 $0 & 0x3FF
  ${If} $1 = 4
    IntOp $2 $0 >> 10
    ${If} $2 = 1
    ${OrIf} $2 = 3
    ${OrIf} $2 = 5
      StrCpy $LANGUAGE ${LANG_TRADCHINESE}
    ${Else}
      StrCpy $LANGUAGE ${LANG_SIMPCHINESE}
    ${EndIf}
  ${Else}
    StrCpy $LANGUAGE ${LANG_ENGLISH}
  ${EndIf}
FunctionEnd

Function un.RelayPickLanguage
  System::Call 'kernel32::GetUserDefaultUILanguage() i .r0'
  IntOp $1 $0 & 0x3FF
  ${If} $1 = 4
    IntOp $2 $0 >> 10
    ${If} $2 = 1
    ${OrIf} $2 = 3
    ${OrIf} $2 = 5
      StrCpy $LANGUAGE ${LANG_TRADCHINESE}
    ${Else}
      StrCpy $LANGUAGE ${LANG_SIMPCHINESE}
    ${EndIf}
  ${Else}
    StrCpy $LANGUAGE ${LANG_ENGLISH}
  ${EndIf}
FunctionEnd

Section "$(RL_SEC_APP)" SecProgram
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
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\RelayLauncher" "DisplayVersion" "v0.1.17-relay"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\RelayLauncher" "Publisher" "x6.ai"
  WriteRegDWORD HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\RelayLauncher" "NoModify" 1
  WriteRegDWORD HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\RelayLauncher" "NoRepair" 1
SectionEnd

; Selected by default, so a silent install (/S) creates it too.
Section "$(RL_SEC_DESK)" SecDesktop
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
  !insertmacro MUI_DESCRIPTION_TEXT ${SecProgram} "$(RL_SEC_APP_DESC)"
  !insertmacro MUI_DESCRIPTION_TEXT ${SecDesktop} "$(RL_SEC_DESK_DESC)"
!insertmacro MUI_FUNCTION_DESCRIPTION_END
