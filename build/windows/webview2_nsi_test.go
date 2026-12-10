package webview2nsi

import (
	"os"
	"strings"
	"testing"
)

// webView2PVInstalled matches the installer's pv check: non-empty and not
// the placeholder 0.0.0.0.
func webView2PVInstalled(pv string) bool {
	pv = strings.TrimSpace(pv)
	return pv != "" && pv != "0.0.0.0"
}

func TestWebView2PVInstalled(t *testing.T) {
	for _, c := range []struct {
		pv   string
		want bool
	}{
		{"", false},
		{"   ", false},
		{"0.0.0.0", false},
		{"0.0.0.0 ", false},
		{"120.0.2210.91", true},
		{"1.0.0.0", true},
	} {
		if got := webView2PVInstalled(c.pv); got != c.want {
			t.Errorf("%q: %v, want %v", c.pv, got, c.want)
		}
	}
}

// The installer detects WebView2 the way Microsoft documents the Evergreen
// runtime, and bundles the offline x64 installer. The uninstaller does not
// remove that shared runtime.
func TestInstallerBundlesWebView2(t *testing.T) {
	b, err := os.ReadFile("relay-launcher.nsi")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	guid := "{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}"
	if !strings.Contains(s, guid) {
		t.Fatal("missing WebView2 client guid")
	}
	for _, path := range []string{
		`SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\${WV2_GUID}`,
		`Software\Microsoft\EdgeUpdate\Clients\${WV2_GUID}`,
	} {
		if !strings.Contains(s, path) {
			t.Errorf("missing registry path %s", path)
		}
	}
	if !strings.Contains(s, `HKLM`) || !strings.Contains(s, `HKCU`) {
		t.Fatal("detection does not read both HKLM and HKCU")
	}
	if !strings.Contains(s, `0.0.0.0`) {
		t.Fatal("detection does not reject pv 0.0.0.0")
	}
	if !strings.Contains(s, "MicrosoftEdgeWebView2RuntimeInstallerX64.exe") {
		t.Fatal("offline installer is not embedded")
	}
	if !strings.Contains(s, "MicrosoftEdgeWebview2Setup.exe") {
		t.Fatal("slim setup does not bundle the Evergreen bootstrapper")
	}
	if !strings.Contains(s, "RelayLauncher-Setup-Offline.exe") {
		t.Fatal("offline setup is not named")
	}
	if !strings.Contains(s, "/silent /install") {
		t.Fatal("installer is not run /silent /install")
	}
	fn := s[strings.Index(s, "Function EnsureWebView2"):strings.Index(s, "FunctionEnd\n\n!insertmacro MUI_PAGE_WELCOME")]
	if strings.Contains(fn, "3010") {
		t.Fatal("an admin install returns on the bootstrapper exit code")
	}
	if !strings.Contains(fn, "Call WaitForWebView2") || !strings.Contains(fn, "/silent /install") {
		t.Fatal("EnsureWebView2 does not install silently and wait for the runtime")
	}
	if strings.Contains(fn, "developer.microsoft.com") || strings.Contains(fn, "could not download") {
		t.Fatal("setup asks the user to download WebView2")
	}
	if !strings.Contains(s, "Installing WebView2 runtime") {
		t.Fatal("no detail line")
	}
	for _, piece := range []string{
		`MUI_LANGUAGE "SimpChinese"`,
		`MUI_LANGUAGE "TradChinese"`,
		"GetUserDefaultUILanguage",
		"LANG_SIMPCHINESE",
		"LANG_TRADCHINESE",
		"正在安装 WebView2",
		"正在安裝 WebView2",
		"Function un.onInit",
	} {
		if !strings.Contains(s, piece) {
			t.Errorf("installer language rule missing %s", piece)
		}
	}
	un := s[strings.Index(s, `Section "Uninstall"`):]
	if strings.Contains(un, "WebView2") || strings.Contains(un, "EdgeUpdate") || strings.Contains(un, "MicrosoftEdge") {
		t.Fatal("uninstaller mentions WebView2")
	}
	if strings.Contains(s, "WebView2, which current Windows 11 includes, is required") {
		t.Fatal("finish page still says the user must already have WebView2")
	}
	det, err := os.ReadFile("webview2-detect-test.nsi")
	if err != nil {
		t.Fatal(err)
	}
	d := string(det)
	for _, path := range []string{
		`SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\${WV2_GUID}`,
		`Software\Microsoft\EdgeUpdate\Clients\${WV2_GUID}`,
		"0.0.0.0",
		guid,
	} {
		if !strings.Contains(d, path) {
			t.Errorf("wine detect script missing %s", path)
		}
	}
}
