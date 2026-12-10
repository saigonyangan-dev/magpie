; Runs the same WebView2 registry check as relay-launcher.nsi and writes
; "yes" or "no" to Z:\tmp\webview2-detect-result.txt. Used under Wine.
Unicode True
!include "LogicLib.nsh"
!include "x64.nsh"

!define WV2_GUID "{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}"

Name "WebView2 detect"
OutFile "webview2-detect-test.exe"
SilentInstall silent
RequestExecutionLevel user

Function WebView2PVGood
  StrCpy $1 "no"
  ${If} $0 != ""
  ${AndIf} $0 != "0.0.0.0"
    StrCpy $1 "yes"
  ${EndIf}
FunctionEnd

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

Section
  Call WebView2Installed
  Pop $0
  FileOpen $1 "Z:\tmp\webview2-detect-result.txt" w
  FileWrite $1 $0
  FileClose $1
SectionEnd
