package gui

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// Nav pages are hidden from navHides, which assigns button.hidden. An
// attribute on the button in index.html is overwritten and conflicts with
// every upstream edit of that line.
func TestRelayNavHidesInScriptOnly(t *testing.T) {
	js, err := os.ReadFile("assets/app.js")
	if err != nil {
		t.Fatal(err)
	}
	html, err := os.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	relay, err := os.ReadFile("assets/plugins/relay/relay.js")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(relay), `hides: ["sessions", "library", "artifacts", "routing", "groups", "gateway", "usage", "masking", "plugins"]`) {
		t.Fatal("relay.hides is missing")
	}
	if !strings.Contains(string(js), "relay.hides.includes(b.dataset.view)") {
		t.Fatal("navHides does not apply relay.hides")
	}
	home, err := os.ReadFile("assets/relayhome.js")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(home), `show("providers")`) || strings.Contains(string(home), "shell.hidden = true") {
		t.Fatal("the main screen still opens the Magpie providers page")
	}
	if !strings.Contains(string(home), `api("x6/login"`) {
		t.Fatal("login does not stay on the main screen")
	}
	if !strings.Contains(string(home), `w.Window.Minimise()`) || !strings.Contains(string(home), `w.Window.Close()`) {
		t.Fatal("the header does not minimise to the taskbar and close to the tray")
	}
	if strings.Contains(string(home), "Window.Quit") || strings.Contains(string(home), "Application.Quit") {
		t.Fatal("the window close button quits the app")
	}
	css, err := os.ReadFile("assets/relayhome.css")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(css), "--wails-draggable: drag") || strings.Contains(string(css), "app-region: drag") || strings.Contains(string(css), "-webkit-app-region: drag") {
		t.Fatal("the header is a native drag region, so WebView2 drops its clicks")
	}
	if !strings.Contains(string(css), "body.mac.window .rh-top") || !strings.Contains(string(css), "padding-left: calc(96px / var(--zoom, 1))") {
		t.Fatal("the Mac header does not drag, or it sits under the traffic lights")
	}
	if !strings.Contains(string(home), `data-cap="min"`) || !strings.Contains(string(home), `data-cap="close"`) {
		t.Fatal("minimise and close are missing")
	}
	if !strings.Contains(string(home), `src="icons/x6-app.png"`) || strings.Contains(string(home), `class="rh-mark" aria-hidden="true">X6`) {
		t.Fatal("the header still draws the X6 text badge")
	}
	if !strings.Contains(string(home), `postMessage("wails:drag")`) {
		t.Fatal("a header press does not start a caption drag")
	}
	if !strings.Contains(string(home), `e.target.closest("button, a, input, label, .rh-tools, .rh-win")`) {
		t.Fatal("a header press on a button, link or input starts a drag")
	}
	if !strings.Contains(string(css), ".rh-hlabel") || !strings.Contains(string(css), "max-width: 520px") || strings.Contains(string(css), "max-width: 780px") {
		t.Fatal("button words hide too early for a 660px window")
	}
	if !strings.Contains(string(home), "rh-baltext") || !strings.Contains(string(home), "pullSession") {
		t.Fatal("the account line does not keep the saved balance on screen")
	}
	if !strings.Contains(string(home), `orgDefault: "Default organization"`) || !strings.Contains(string(home), "function orgName") {
		t.Fatal("the default organization name is not localized")
	}
	app, err := os.ReadFile("app.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(app), "relayTrayClickRestores()") {
		t.Fatal("a tray click does not restore the window")
	}
	if !strings.Contains(string(html), `<script src="plugins/relay/relay.js"></script>`) {
		t.Fatal("index.html does not load relay.js before the page")
	}
	nav := regexp.MustCompile(`(?s)<nav class="seg" id="nav".*?</nav>`).Find(html)
	if nav == nil {
		t.Fatal("nav not found")
	}
	btn := regexp.MustCompile(`<button data-view="([^"]+)"[^>]*>`)
	for _, m := range btn.FindAllSubmatch(nav, -1) {
		if strings.Contains(string(m[0]), " hidden") {
			t.Errorf("nav button %s is hidden in HTML; navHides is the one mechanism", m[1])
		}
	}
}

// The main window's screen is relayhome.js's; the upstream pages behind it
// are hidden for good, so neither load() nor x6Sync() may read and draw
// them there: right after login that was most of what blocked the page
// until WebView2 reloaded it (HANDOVER.md, P0 login freeze).
func TestRelayMainWindowSkipsUpstreamPages(t *testing.T) {
	js, err := os.ReadFile("assets/app.js")
	if err != nil {
		t.Fatal(err)
	}
	relay, err := os.ReadFile("assets/plugins/relay/relay.js")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(relay), `window.relayHomeMain = document.body.classList.contains("window")`) {
		t.Fatal("relay.js does not mark the main window")
	}
	s := string(js)
	if !strings.Contains(s, "if (window.relayHomeMain) { load.done = true;") {
		t.Fatal("load() still reads the state in the Relay Launcher main window")
	}
	r := string(relay)
	if !strings.Contains(r, `if (!main) asks.push(api("providers")`) {
		t.Fatal("x6Sync still polls the providers list in the main window")
	}
	if !strings.Contains(r, "if (!main && logged && was !== true") {
		t.Fatal("x6Sync still reads the state in the main window")
	}
}

// A session read that failed is not a logout: taking the saved key down on
// it locked an install out of X6 for good, since the key's secret is handed
// out once.
func TestRelaySyncKeepsTheKeyWhenTheSessionReadFails(t *testing.T) {
	relay, err := os.ReadFile("assets/plugins/relay/relay.js")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(relay), "var no = sOk && !s.loggedIn && !s.error &&") {
		t.Fatal("x6Sync treats a failed session read as logged out")
	}
}

// A saved X6 key is replaced from the same API key field. The field is
// not gated on an empty key list, and Save is in scope when the relay
// bar is built: it is a function declaration, and the button it updates
// is created before the return.
func TestRelayEditorReplacesKey(t *testing.T) {
	js, err := os.ReadFile("assets/app.js")
	if err != nil {
		t.Fatal(err)
	}
	relay, err := os.ReadFile("assets/plugins/relay/relay.js")
	if err != nil {
		t.Fatal(err)
	}
	s := string(js)
	if strings.Contains(s, "keyList?.length") && strings.Contains(s, "relayOnly && !p?.keyList") {
		t.Fatal("relay editor hides the API key once a key is saved")
	}
	if !strings.Contains(s, "else if (ro) relay.key(ed, p, keyWrap)") {
		t.Fatal("relay editor has no API key field")
	}
	if !strings.Contains(s, "if (!ro && p?.keyList?.length)") {
		t.Fatal("relay editor still shows the Accounts list in place of the key field")
	}
	if strings.Contains(string(relay), "keyList") {
		t.Fatal("relay key field is gated on the key list")
	}
	if !strings.Contains(s, "function save()") {
		t.Fatal("provider save is not a function declaration")
	}
	bar := strings.Index(s, `const saveBtn = el("button", "text primary"`)
	back := strings.Index(s, "if (ro) return relay.bar(")
	fn := strings.Index(s, "function save()")
	if bar < 0 || back < 0 || fn < 0 || !(bar < back && back < fn) {
		t.Fatalf("relay Save button is not wired to save() (bar %d back %d fn %d)", bar, back, fn)
	}
}
