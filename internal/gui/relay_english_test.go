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

// English with the server's default org name (默认组织) shows Default
// organization. A renamed org is left as it is. The rendered main window
// and Settings contain no Chinese except the language picker's own names.
func TestEnglishDefaultOrgHasNoCJK(t *testing.T) {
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
	dir := t.TempDir()
	page := filepath.Join(dir, "page.html")
	html := `<!doctype html>
<html lang="en"><head><meta charset="utf-8"></head><body>
<script>
window.bootPrefs = { product: "Relay Launcher", lang: "en" };
window.relayFixture = {
  version: "v0.1.17-relay",
  console: "https://console.x6.ai",
  rulesRevision: "2026-12-05.1",
  session: { loggedIn: true, line: "cn", org: "默认组织", balance: "36.17871", currency: "USD" },
  cards: [
    { id: "claude-desktop", name: "Claude", installed: true, wired: true, version: "18.19841.1.0", icon: "claude" },
    { id: "codex", name: "Codex", installed: false, download: "https://example.com", icon: "codex" }
  ]
};
</script>
<script src="file://` + js + `"></script>
<script>
var cjk = /[\u3400-\u9fff\uf900-\ufaff]/;
function bits(root) {
  var out = [];
  var walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
  var n;
  while ((n = walker.nextNode())) {
    if (n.parentElement && n.parentElement.closest("#rhLang")) continue;
    out.push(n.textContent);
  }
  root.querySelectorAll("[title], [aria-label]").forEach(function (el) {
    if (el.closest("#rhLang")) return;
    if (el.title) out.push(el.title);
    if (el.getAttribute("aria-label")) out.push(el.getAttribute("aria-label"));
  });
  return out.join("\n");
}
function pad(sel) {
  var el = document.querySelector(sel);
  return el ? getComputedStyle(el).paddingLeft : "missing";
}
var lines = [];
function check(label) {
  ["home", "settings"].forEach(function (p) {
    window.relayShow(p);
    var text = bits(document.getElementById("relayShell"));
    var bad = text.match(cjk);
    if (bad) lines.push(label + " " + p + " has " + bad[0] + " in " + JSON.stringify(text));
    if (label === "default" && text.indexOf("Default organization") < 0) lines.push(label + " " + p + " missing Default organization");
    if (label === "renamed" && (text.indexOf("Northwind") < 0 || text.indexOf("Default organization") >= 0)) lines.push(label + " " + p + " changed a renamed org: " + JSON.stringify(text));
  });
}
["默认组织", "", "default", "Default", "預設組織"].forEach(function (org) {
  window.relayFixture.session.org = org;
  check("default");
});
window.relayFixture.session.org = "Northwind";
check("renamed");
window.relayShow("settings");
var account = pad(".rh-v.rh-acct");
var version = pad(".rh-block .rh-v");
if (account !== version) lines.push("settings account padding " + account + " version row " + version);
document.body.insertAdjacentHTML("beforeend", "<pre id=out>" + (lines.length ? lines.join("\n") : "OK") + "</pre>");
</script>
</body></html>`
	if err := os.WriteFile(page, []byte(html), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, chrome, "--headless=new", "--no-sandbox", "--disable-gpu", "--disable-dev-shm-usage", "--virtual-time-budget=2000", "--dump-dom", "file://"+page)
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
		t.Fatalf("chrome: %v\n%s", err, text)
	}
	j := strings.Index(text[i:], "</pre>")
	got := text[i+len(`<pre id="out">`) : i+j]
	if got != "OK" {
		t.Fatal(got)
	}
}
