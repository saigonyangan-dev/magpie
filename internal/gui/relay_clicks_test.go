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

// findChrome locates a headless-capable browser: the CLI names on Unix, and
// the installed path on Windows, where google-chrome is not a command.
func findChrome(t *testing.T) string {
	t.Helper()
	for _, name := range []string{"google-chrome", "google-chrome-stable", "chrome"} {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	for _, p := range []string{
		filepath.Join(os.Getenv("ProgramFiles"), "Google", "Chrome", "Application", "chrome.exe"),
		filepath.Join(os.Getenv("ProgramFiles(x86)"), "Google", "Chrome", "Application", "chrome.exe"),
		filepath.Join(os.Getenv("LOCALAPPDATA"), "Google", "Chrome", "Application", "chrome.exe"),
	} {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	t.Skip("chrome is not installed")
	return ""
}

// chromeDom loads html in headless chrome and returns the text of its
// <pre id="out">: the page's own verdict on what it saw.
func chromeDom(t *testing.T, chrome, html string, args ...string) string {
	t.Helper()
	dir := t.TempDir()
	page := filepath.Join(dir, "page.html")
	if err := os.WriteFile(page, []byte(html), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	argv := append([]string{"--headless=new", "--no-sandbox", "--disable-gpu", "--disable-dev-shm-usage"}, args...)
	argv = append(argv, "file://"+page)
	cmd := exec.CommandContext(ctx, chrome, argv...)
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
	deadline := time.Now().Add(25 * time.Second)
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
		t.Fatalf("chrome produced no result\n%s", text)
	}
	j := strings.Index(text[i:], "</pre>")
	return text[i+len(`<pre id="out">`) : i+j]
}

// Header buttons, row actions and a row at the bottom of the list receive
// clicks. A press on the title asks the window to drag; a press on a button
// does not. The page is loaded at 100%, 125% and 150%.
func TestRelayClicksAtEachScale(t *testing.T) {
	chrome := findChrome(t)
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
			html := relayClickPage(js, css)
			got := chromeDom(t, chrome, html, "--force-device-scale-factor="+scale, "--virtual-time-budget=2000", "--dump-dom")
			if got != "OK" {
				t.Fatal(got)
			}
		})
	}
}

func relayClickPage(js, css string) string {
	return `<!doctype html>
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
}

// The main window's shell (relayhome.js) is drawn from /api/relay/home and
// /api/x6/session alone. relay.js there must not read the state or the
// providers list: after login those are what blocked the page until
// WebView2 reloaded it (HANDOVER.md, P0 login freeze). The tray panel
// keeps both.
func TestRelaySyncSkipsStateInMainWindow(t *testing.T) {
	chrome := findChrome(t)
	js, err := filepath.Abs("assets/plugins/relay/relay.js")
	if err != nil {
		t.Fatal(err)
	}
	page := func(body string, want []string, forbid []string) string {
		return `<!doctype html>
<html lang="en"><head><meta charset="utf-8"></head><body class="` + body + `">
<div id="view-agents"></div><div id="view-providers"></div>
<script>
window.bootPrefs = { product: "Relay Launcher", lang: "en" };
window.calls = [];
window.state = { agents: [] };
window.view = "agents"; window.adding = false; window.editing = null; window.draft = null; window.list = true;
window.show = function () {}; window.loadProvidersNow = function () { return Promise.resolve(); };
window.renderAgents = function () { window.rendered = (window.rendered || 0) + 1; };
window.t = function (s) { return s; };
window.api = function (p) {
  window.calls.push(p);
  if (p === "x6/session") return Promise.resolve({ loggedIn: true, line: "cn" });
  if (p === "providers") return Promise.resolve({ providers: [], presets: [] });
  if (p === "state") return Promise.resolve({ agents: [] });
  return Promise.resolve(null);
};
</script>
<script src="file://` + js + `"></script>
<script>
setTimeout(function () {
  var lines = [];
  if (window.x6Logged !== true) lines.push("the session was not read");
  if (window.relayHomeMain !== (` + boolLit(body == "window") + `)) lines.push("relayHomeMain is " + window.relayHomeMain);
  var want = ` + jsList(want) + `, forbid = ` + jsList(forbid) + `;
  want.forEach(function (p) { if (window.calls.indexOf(p) < 0) lines.push("did not read " + p); });
  forbid.forEach(function (p) { if (window.calls.indexOf(p) >= 0) lines.push("read " + p + " " + window.calls.filter(function (q) { return q === p; }).length + " times"); });
  document.body.insertAdjacentHTML("beforeend", "<pre id=out>" + (lines.length ? lines.join("\n") : "OK") + "</pre>");
}, 1500);
</script>
</body></html>`
	}
	t.Run("main window", func(t *testing.T) {
		got := chromeDom(t, chrome, page("window", []string{"x6/session"}, []string{"state", "providers"}), "--virtual-time-budget=2500", "--dump-dom")
		if got != "OK" {
			t.Fatal(got)
		}
	})
	t.Run("tray panel", func(t *testing.T) {
		got := chromeDom(t, chrome, page("panel", []string{"x6/session", "providers", "state"}, nil), "--virtual-time-budget=2500", "--dump-dom")
		if got != "OK" {
			t.Fatal(got)
		}
	})
}

func boolLit(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func jsList(items []string) string {
	if len(items) == 0 {
		return "[]"
	}
	q := make([]string, len(items))
	for i, s := range items {
		q[i] = `"` + s + `"`
	}
	return "[" + strings.Join(q, ", ") + "]"
}
