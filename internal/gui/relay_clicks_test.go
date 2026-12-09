package gui

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// Header buttons, row actions and a row at the bottom of the list receive
// clicks. A press on the title asks the window to drag; a press on a button
// does not. The page is loaded at 100%, 125% and 150%.
func TestRelayClicksAtEachScale(t *testing.T) {
	chrome, err := exec.LookPath("google-chrome")
	if err != nil {
		chrome, err = exec.LookPath("google-chrome-stable")
	}
	if err != nil {
		t.Skip("chrome is not installed")
	}
	js, err := filepath.Abs("assets/relayhome.js")
	if err != nil {
		t.Fatal(err)
	}
	css, err := filepath.Abs("assets/relayhome.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, scale := range []string{"1", "1.25", "1.5"} {
		t.Run(scale, func(t *testing.T) {
			if got := relayClickPage(t, chrome, js, css, scale); got != "OK" {
				t.Fatal(got)
			}
		})
	}
}

func relayClickPage(t *testing.T, chrome, js, css, scale string) string {
	t.Helper()
	dir := t.TempDir()
	page := filepath.Join(dir, "page.html")
	html := `<!doctype html>
<html lang="en" class="win"><head><meta charset="utf-8">
<link rel="stylesheet" href="file://` + css + `">
</head><body class="window">
<script>
window.bootPrefs = { product: "Relay Launcher", lang: "en" };
window.relayFixture = {
  version: "v0.1.19-relay",
  console: "https://console.x6.ai",
  session: { loggedIn: true, line: "cn", org: "Northwind", balance: "1", currency: "USD" },
  cards: [
    { id: "codex", name: "Codex", installed: true, wired: false, icon: "codex" },
    { id: "claude", name: "Claude", installed: true, wired: true, icon: "claude" },
    { id: "claude-code", name: "Claude Code", installed: false, download: "https://example.com/claude", icon: "claude" },
    { id: "agy", name: "Antigravity", installed: true, wired: false, icon: "agy" },
    { id: "workbuddy", name: "WorkBuddy", installed: true, wired: false, icon: "workbuddy" },
    { id: "deepseek", name: "DeepSeek Harness", installed: true, wired: false, icon: "deepseek" },
    { id: "gemini", name: "Gemini CLI", installed: true, wired: false, icon: "gemini" },
    { id: "kimi", name: "Kimi Code", installed: false, download: "https://example.com/kimi", icon: "kimi" },
    { id: "bottom", name: "Bottom Row", installed: true, wired: false, icon: "codex" }
  ]
};
window.dragPosts = [];
window.chrome = { webview: { postMessage: function (m) { window.dragPosts.push(m); } } };
</script>
<script src="file://` + js + `"></script>
<script>
var lines = [];
function fail(s) { lines.push(s); }
function press(el) {
  el.dispatchEvent(new MouseEvent("mousedown", { bubbles: true, cancelable: true, button: 0, detail: 1 }));
}
var title = document.querySelector(".rh-word");
press(title);
if (window.dragPosts.indexOf("wails:drag") < 0) fail("title did not drag");
var drags = window.dragPosts.length;
["#rhRefresh", "#rhGear", "[data-act=connect]", "[data-dl]"].forEach(function (sel) {
  var el = document.querySelector(sel);
  if (!el) { fail("missing " + sel); return; }
  press(el);
});
if (window.dragPosts.length !== drags) fail("a button started a drag");
var refresh = document.getElementById("rhRefresh");
refresh.click();
if (!refresh.disabled) fail("refresh did not run");
var bottom = document.querySelector('[data-id="bottom"]');
if (!bottom) fail("bottom row has no button");
else bottom.click();
document.querySelector("[data-dl]").click();
if (window.relayOpened !== "https://example.com/claude") fail("download opened " + window.relayOpened);
var region = getComputedStyle(document.querySelector(".rh-top"));
["app-region", "-webkit-app-region", "--wails-draggable"].forEach(function (name) {
  if ((region.getPropertyValue(name) || "").trim() === "drag") fail(name + " is drag");
});
setTimeout(function () {
  var text = document.getElementById("relayShell").textContent || "";
  if (text.indexOf("Bottom Row connected") < 0) fail("bottom connect did not run: " + text.slice(0, 240));
  document.getElementById("rhGear").click();
  if (!document.getElementById("rhBack")) fail("settings did not open");
  document.body.insertAdjacentHTML("beforeend", "<pre id=out>" + (lines.length ? lines.join("\n") : "OK") + "</pre>");
}, 0);
</script>
</body></html>`
	if err := os.WriteFile(page, []byte(html), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, chrome,
		"--headless=new", "--no-sandbox", "--disable-gpu", "--disable-dev-shm-usage",
		"--force-device-scale-factor="+scale, "--virtual-time-budget=2000", "--dump-dom", "file://"+page)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stderr = io.Discard
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var buf bytes.Buffer
	go func() {
		b := make([]byte, 8192)
		for {
			n, rerr := stdout.Read(b)
			if n > 0 {
				mu.Lock()
				buf.Write(b[:n])
				mu.Unlock()
			}
			if rerr != nil {
				return
			}
		}
	}()
	deadline := time.Now().Add(20 * time.Second)
	var text string
	for time.Now().Before(deadline) {
		mu.Lock()
		text = buf.String()
		mu.Unlock()
		if strings.Contains(text, "</pre>") {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	_ = cmd.Process.Kill()
	_, _ = cmd.Process.Wait()
	i := strings.Index(text, `<pre id="out">`)
	if i < 0 {
		t.Fatalf("scale %s: chrome produced no result\n%s", scale, text)
	}
	j := strings.Index(text[i:], "</pre>")
	return text[i+len(`<pre id="out">`) : i+j]
}
