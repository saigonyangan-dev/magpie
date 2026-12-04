//go:build relayonly

package gui

func init() {
	webView2Words = map[string][2]string{
		"en": {"Relay Launcher needs WebView2",
			"Relay Launcher's window needs Microsoft Edge WebView2 Runtime, which isn't installed.\r\n\r\n" +
				"The installer installs it. If you used the portable zip, install the runtime and open Relay Launcher again:\r\n%s\r\n\r\n" +
				"or in a terminal:\r\nwinget install Microsoft.EdgeWebView2Runtime\r\n\r\n" +
				"Open the download page now?"},
		"zh": {"Relay Launcher 需要 WebView2",
			"Relay Launcher 的窗口需要 Microsoft Edge WebView2 运行时，这台电脑上没有安装。\r\n\r\n" +
				"安装程序会装上它。如果用的是便携压缩包，请先安装运行时再打开 Relay Launcher：\r\n%s\r\n\r\n" +
				"或在终端里运行：\r\nwinget install Microsoft.EdgeWebView2Runtime\r\n\r\n" +
				"现在打开下载页面吗？"},
		"zh-TW": {"Relay Launcher 需要 WebView2",
			"Relay Launcher 的視窗需要 Microsoft Edge WebView2 執行階段，這台電腦上沒有安裝。\r\n\r\n" +
				"安裝程式會裝上它。如果用的是便攜壓縮檔，請先安裝執行階段再打開 Relay Launcher：\r\n%s\r\n\r\n" +
				"或在終端機裡執行：\r\nwinget install Microsoft.EdgeWebView2Runtime\r\n\r\n" +
				"現在開啟下載頁面嗎？"},
		"ja": {"Relay Launcher には WebView2 が必要です",
			"Relay Launcher のウィンドウには Microsoft Edge WebView2 ランタイムが必要ですが、インストールされていません。\r\n\r\n" +
				"インストーラーがインストールします。ポータブル版を使った場合は、ランタイムを入れてから Relay Launcher を開いてください：\r\n%s\r\n\r\n" +
				"またはターミナルで：\r\nwinget install Microsoft.EdgeWebView2Runtime\r\n\r\n" +
				"今すぐダウンロードページを開きますか？"},
		"de": {"Relay Launcher braucht WebView2",
			"Das Fenster von Relay Launcher braucht die Microsoft Edge WebView2 Runtime, die nicht installiert ist.\r\n\r\n" +
				"Das Setup installiert sie. Bei der portablen Zip zuerst die Runtime installieren und Relay Launcher erneut öffnen:\r\n%s\r\n\r\n" +
				"oder im Terminal:\r\nwinget install Microsoft.EdgeWebView2Runtime\r\n\r\n" +
				"Die Download-Seite jetzt öffnen?"},
	}
}
