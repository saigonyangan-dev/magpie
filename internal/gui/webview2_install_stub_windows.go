//go:build windows && !nogui && !relayonly

package gui

import "errors"

// Stock magpie does not embed Microsoft's bootstrapper. Relay Launcher does,
// in webview2_install_windows.go.
func webView2AutoInstall() error {
	return errors.New("WebView2 bootstrapper is not bundled")
}

func webView2UpgradeOld(string) {}
