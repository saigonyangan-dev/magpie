package agent

// Relay Launcher's force restart (2026-12-10, 杨总): an agent reads its
// config once, at start, so a copy already running when the launcher
// connects it keeps calling its old endpoint until it is quit and opened
// again. After Connect or Reconnect the launcher ends every running copy of
// the agent at once, without asking (the product owner's call: no prompt,
// a CLI's session in progress is ended too), then opens the desktop app
// again when it was running. A CLI that was running is reported, for the
// launcher to open a fresh terminal.

import (
	"context"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/yetone/magpie/internal/proc"
)

// killSpec is how one agent's running copies are found.
type killSpec struct {
	// app is the desktop app: its macOS bundle (by id and names, the
	// bundle path then matched in a process's command line) and, on
	// Windows, its image name with a test of the full image path
	app    *desktopApp
	winApp []restartable
	// cli is the command-line program's name ("" for none); node holds
	// npm package paths, matched in a node or bun process's command line
	cli  string
	node []string
	// skip says a process that matched the CLI belongs to something else
	// (the Claude desktop app's own Claude Code)
	skip []string
	// appBuilds: every build of app (desktopApp.more) is looked for on a
	// Mac, not only the first (OpenCode, OpenCode Beta, OpenCode Dev and
	// OpenCode (Rune) all read ~/.config/opencode)
	appBuilds bool
	// linuxApp are pgrep -f patterns (ERE) for the desktop app's own
	// processes on Linux, which have no bundle (/opt/OpenCode/…)
	linuxApp []string
	// sidecar are the programs the desktop app carries to serve it in the
	// background (OpenCode's opencode-cli serve --service): ended with the
	// app, wherever they run from, but neither opened again as the app
	// nor given a terminal. A service left running keeps the config it
	// read at start, and the next app or TUI reuses it (anomalyco/opencode
	// #58141, #64661), so it is ended even with no app open.
	sidecar []string
}

var forceSpecs = map[string]killSpec{
	"codex": {
		app:    ptrApp(desktopApps["codex"]),
		winApp: []restartable{codexWinApp, {winExe: "codex.exe", win: func(image string) bool { return winHas(image, `\WindowsApps\OpenAI.Codex_`) }}},
		cli:    "codex", node: []string{"@openai/codex/"},
		skip: []string{`\windowsapps\openai.codex_`},
	},
	"claude-desktop": {
		app:    ptrApp(claudeDesktopApp),
		winApp: []restartable{restartApps["claude-desktop"]},
	},
	"claude": {
		cli: "claude", node: []string{"@anthropic-ai/claude-code/"},
		skip: []string{`\anthropicclaude\`, `\windowsapps\claude_`, `\windowsapps\anthropicpbc.claude_`, `\claude\claude-code\`, `/application support/claude/`, `claude.app/contents/`},
	},
	"antigravity": {
		app:    ptrApp(desktopApps["antigravity"]),
		winApp: []restartable{restartApps["antigravity"]},
	},
	"workbuddy": {
		app:    ptrApp(workbuddyApp),
		winApp: []restartable{restartApps["workbuddy"]},
	},
	"dsh": {
		app: ptrApp(desktopApps["dsh"]),
		// DeepSeek's own app and the community's DSH NEXT and DSH Desktop,
		// the same runtime on ~/.dsh (desktopApps["dsh"])
		winApp: []restartable{
			{winExe: "DeepSeek Harness.exe", win: func(image string) bool { return winBase(image, "DeepSeek Harness.exe") }},
			{winExe: "DSH NEXT.exe", win: func(image string) bool { return winBase(image, "DSH NEXT.exe") }},
			{winExe: "DSH Desktop.exe", win: func(image string) bool { return winBase(image, "DSH Desktop.exe") }},
		},
		cli: "dsh",
	},
	"gemini": {cli: "gemini", node: []string{"@google/gemini-cli/"}},
	"kimi":   {cli: "kimi", node: []string{"kimi_cli", "kimi-cli"}},
	// OpenCode: the CLI and its desktop apps (opencode_desktop.go) read
	// one ~/.config/opencode, and since OpenCode 2 both talk to one
	// background service, opencode[-cli] serve --service, registered in
	// $XDG_STATE_HOME/opencode/service.json. Connect ends the app, the
	// TUI and that service, then opens again what was open.
	"opencode": {
		app: ptrApp(openCodeDesktop), appBuilds: true,
		winApp:   openCodeWinApps(),
		linuxApp: []string{`^/opt/OpenCode( Beta| Dev)?/`, `^([^ ]*/)?opencode-rune(-stable|-beta)?( |$)`, `^/usr/share/opencode-rune/`},
		cli:      "opencode", node: []string{"opencode-ai/", "@opencode/cli/"},
		sidecar: []string{"opencode-cli", "opencode"},
	},
	"grok":     {cli: "grok"},
	"cline":    {cli: "cline", node: []string{"node_modules/cline/"}},
	"qoder":    {cli: "qodercli", node: []string{"@qoder-ai/qodercli/"}},
	"qoder-cn": {cli: "qoderclicn", node: []string{"@qodercn-ai/qoderclicn/"}},
	"qwen":     {cli: "qwen", node: []string{"@qwen-code/qwen-code/"}},
	"droid":    {cli: "droid", node: []string{"@factory/cli/", "@factory-ai/"}},
	"hermes":   {cli: "hermes", node: []string{"hermes_cli", "hermes-agent"}},
	"pi":       {cli: "pi", node: []string{"@mariozechner/pi-coding-agent/", "@earendil-works/pi-coding-agent/"}},
}

func ptrApp(a desktopApp) *desktopApp { return &a }

// Restarted is what ForceRestart did.
type Restarted struct {
	// Ended is how many processes were ended
	Ended int `json:"ended"`
	// App: the desktop app was running and was opened again
	App bool `json:"app,omitempty"`
	// CLI: an interactive CLI was running (not a background server), for
	// the launcher to open a new terminal
	CLI bool `json:"cli,omitempty"`
	// Err is why the app didn't open again, when it didn't
	Err string `json:"err,omitempty"`
	// Dir is the working folder of an interactive CLI that was ended,
	// where it could be read (macOS and Linux), for the new terminal
	Dir string `json:"dir,omitempty"`
}

// background are the CLI subcommands that serve another program, not a
// terminal session: ended, but no new terminal is opened for them.
var background = []string{" app-server", " mcp-server", " exec-server", " proto", " acp", "--acp", " serve"}

// forceProc is one running process to end.
type forceProc struct {
	pid  int
	app  bool
	cli  bool // an interactive CLI session
	main winProc
	// start is when the process started, zero when it can't be read
	start time.Time
}

// ForceRestart ends every running copy of agent id, desktop app and CLI,
// and opens the desktop app again when it was running.
func ForceRestart(ctx context.Context, id string) Restarted {
	return forceRestart(ctx, id, nil)
}

// ForceRestartAtStart is the launcher's start after a quit put the agents
// back: the desktop app is ended and opened again as ForceRestart does,
// but a CLI only when it started after quitAt. A CLI running since before
// the quit already calls the launcher's gateway and goes on once it is
// back; one started while the launcher was closed read the config the
// quit put back and is restarted. With no quitAt (a first start, a
// crash), or a start that can't be read, the CLI is left alone.
func ForceRestartAtStart(ctx context.Context, id string, quitAt time.Time) Restarted {
	return forceRestart(ctx, id, func(p forceProc) bool { return p.app || startedAfter(p.start, quitAt) })
}

// startedAfter says whether a process that started at start started after
// quitAt, false when either is unknown. A Mac's or Linux's start is read
// to the second (ps etime), so one within a second of the quit is taken
// as before it.
func startedAfter(start, quitAt time.Time) bool {
	return !start.IsZero() && !quitAt.IsZero() && start.After(quitAt.Add(time.Second))
}

func forceRestart(ctx context.Context, id string, keep func(forceProc) bool) Restarted {
	spec, ok := forceSpecs[id]
	if !ok {
		return Restarted{}
	}
	find := func() []forceProc {
		ps := findForce(spec)
		if keep == nil {
			return ps
		}
		var out []forceProc
		for _, p := range ps {
			if keep(p) {
				out = append(out, p)
			}
		}
		return out
	}
	ps := find()
	var r Restarted
	if len(ps) == 0 {
		return r
	}
	var main *winProc
	for i, p := range ps {
		if p.app {
			r.App = true
			if restartOnWindows && main == nil && ps[i].main.image != "" {
				main = &ps[i].main
			}
		}
		if p.cli {
			r.CLI = true
			if r.Dir == "" && !restartOnWindows {
				r.Dir = procDir(p.pid)
			}
		}
	}
	r.Ended = endForce(ps)
	// wait for them to be gone, so the app's single-instance lock is free
	end := time.Now().Add(8 * time.Second)
	for time.Now().Before(end) && len(find()) > 0 {
		select {
		case <-ctx.Done():
			return r
		case <-time.After(250 * time.Millisecond):
		}
	}
	if r.App {
		appQuitDone(id)
		if err := OpenInstalledApp(ctx, id); err != nil {
			if main == nil || winLaunch(*main) != nil {
				r.Err = err.Error()
			}
		}
	}
	return r
}

// procDir is the working folder of process pid on macOS or Linux, "" when
// it can't be read. A var for tests.
var procDir = func(pid int) string {
	if proc.Isolated() {
		return ""
	}
	if restartOnLinux {
		d, _ := os.Readlink("/proc/" + strconv.Itoa(pid) + "/cwd")
		return d
	}
	out, err := proc.Command("lsof", "-a", "-p", strconv.Itoa(pid), "-d", "cwd", "-Fn").Output()
	if err != nil {
		return ""
	}
	for _, l := range strings.Split(string(out), "\n") {
		if strings.HasPrefix(l, "n/") {
			return strings.TrimSpace(l[1:])
		}
	}
	return ""
}

func findForce(spec killSpec) []forceProc {
	if restartOnWindows {
		return findForceWin(spec)
	}
	if restartOnMac || restartOnLinux {
		return findForceUnix(spec)
	}
	return nil
}

func lowerSlash(s string) string { return strings.ToLower(strings.ReplaceAll(s, `\`, "/")) }

func skipped(spec killSpec, s string) bool {
	l := strings.ToLower(s)
	ls := lowerSlash(s)
	for _, k := range spec.skip {
		if strings.Contains(l, k) || strings.Contains(ls, lowerSlash(k)) {
			return true
		}
	}
	return false
}

func interactive(cmd string) bool {
	l := strings.ToLower(cmd)
	for _, b := range background {
		if strings.Contains(l, b) {
			return false
		}
	}
	return true
}

func findForceWin(spec killSpec) []forceProc {
	var out []forceProc
	seen := map[int]bool{os.Getpid(): true}
	add := func(p forceProc) {
		if !seen[p.pid] {
			seen[p.pid] = true
			out = append(out, p)
		}
	}
	for _, r := range spec.winApp {
		if r.win == nil {
			continue
		}
		var mine []winProc
		for _, p := range winProcs(r.winExe) {
			if r.win(p.image) {
				mine = append(mine, p)
			}
		}
		pids := map[int]bool{}
		for _, p := range mine {
			pids[p.pid] = true
		}
		for _, p := range mine {
			fp := forceProc{pid: p.pid, app: true, start: p.start}
			if !pids[p.parent] {
				fp.main = p
			}
			add(fp)
		}
	}
	if spec.cli != "" {
		for _, p := range winProcs(spec.cli + ".exe") {
			if seen[p.pid] || skipped(spec, p.image) || skipped(spec, p.cmd) {
				continue
			}
			add(forceProc{pid: p.pid, cli: interactive(p.cmd) && !sidecarOf(spec, p.cmd), start: p.start})
		}
	}
	// the desktop app's background service (opencode-cli.exe serve), ended
	// whether or not the app is open, never opened again by itself
	for _, sc := range spec.sidecar {
		if sc == spec.cli {
			continue
		}
		for _, p := range winProcs(sc + ".exe") {
			if !seen[p.pid] {
				add(forceProc{pid: p.pid, start: p.start})
			}
		}
	}
	if len(spec.node) > 0 {
		for _, exe := range []string{"node.exe", "bun.exe", "python.exe", "pythonw.exe"} {
			for _, p := range winProcs(exe) {
				cmd := lowerSlash(p.cmd)
				for _, n := range spec.node {
					if strings.Contains(cmd, strings.ToLower(n)) && !skipped(spec, p.cmd) {
						add(forceProc{pid: p.pid, cli: interactive(p.cmd), start: p.start})
						break
					}
				}
			}
		}
	}
	return out
}

func endForce(ps []forceProc) int {
	n := 0
	for _, p := range ps {
		if restartOnWindows {
			if winEnd(p.pid) == nil {
				n++
			}
			continue
		}
		if killPid(p.pid) == nil {
			n++
		}
	}
	return n
}

// killPid ends pid on macOS or Linux at once (SIGKILL). A var for tests.
var killPid = func(pid int) error {
	if proc.Isolated() {
		return nil
	}
	return proc.Command("kill", "-9", strconv.Itoa(pid)).Run()
}

// unixProc is a process pidsMatching found: its command line and when it
// started (zero when ps didn't say).
type unixProc struct {
	cmd   string
	start time.Time
}

// pidsMatching lists the command line and start of each process a pgrep
// -f pattern matches, by pid. A var for tests.
var pidsMatching = func(pat string) map[int]unixProc {
	if proc.Isolated() {
		return nil
	}
	out, _ := proc.Command("pgrep", "-f", pat).Output()
	ids := strings.Fields(string(out))
	if len(ids) == 0 {
		return nil
	}
	out, _ = proc.Command("ps", "-o", "pid=,etime=,command=", "-p", strings.Join(ids, ",")).Output()
	return parsePS(string(out), time.Now())
}

// parsePS reads ps -o pid=,etime=,command= at now.
func parsePS(out string, now time.Time) map[int]unixProc {
	m := map[int]unixProc{}
	for _, l := range strings.Split(strings.TrimSpace(out), "\n") {
		f := strings.Fields(l)
		if len(f) < 3 {
			continue
		}
		pid, err := strconv.Atoi(f[0])
		if err != nil {
			continue
		}
		p := unixProc{}
		if d, ok := parseEtime(f[1]); ok {
			p.start = now.Add(-d)
		}
		// the command line as ps printed it, past the pid and etime
		rest := strings.TrimSpace(l)
		for i := 0; i < 2; i++ {
			rest = strings.TrimLeft(rest[len(strings.Fields(rest)[0]):], " \t")
		}
		p.cmd = strings.TrimSpace(rest)
		m[pid] = p
	}
	return m
}

// parseEtime reads ps's elapsed time, [[dd-]hh:]mm:ss.
func parseEtime(s string) (time.Duration, bool) {
	days := 0
	if d, rest, ok := strings.Cut(s, "-"); ok {
		n, err := strconv.Atoi(d)
		if err != nil {
			return 0, false
		}
		days, s = n, rest
	}
	parts := strings.Split(s, ":")
	if len(parts) < 2 || len(parts) > 3 {
		return 0, false
	}
	secs := 0
	for _, x := range parts {
		n, err := strconv.Atoi(x)
		if err != nil || n < 0 {
			return 0, false
		}
		secs = secs*60 + n
	}
	return time.Duration(days*86400+secs) * time.Second, true
}

// cliPattern is the pgrep -f pattern (ERE) for CLI program cli: the
// program itself, or the script a node, bun or python runs, with any
// flags before it (python3.12 …/hermes, /usr/bin/python3 -u …/hermes,
// node --no-warnings …/hermes); not any command that merely names a file
// called like it.
func cliPattern(cli string) string {
	c := regexp.QuoteMeta(cli)
	return `^([^ ]*/)?` + c + `( |$)|^([^ ]*/)?(node|bun|python[0-9.]*)( -[^ ]+)* ([^ ]*/)?` + c + `( |$)`
}

func findForceUnix(spec killSpec) []forceProc {
	var out []forceProc
	seen := map[int]bool{os.Getpid(): true, os.Getppid(): true}
	addApp := func(pat string) {
		for pid, p := range pidsMatching(pat) {
			if seen[pid] {
				continue
			}
			seen[pid] = true
			if sidecarOf(spec, p.cmd) {
				out = append(out, forceProc{pid: pid, start: p.start})
				continue
			}
			out = append(out, forceProc{pid: pid, app: true, start: p.start})
		}
	}
	if spec.app != nil && restartOnMac {
		apps := []desktopApp{*spec.app}
		if spec.appBuilds {
			apps = spec.app.builds()
		}
		for _, app := range apps {
			for _, b := range macBundles(app) {
				if app.id != "" && bundleExecutable(b, app.id) == "" {
					continue
				}
				addApp("^" + regexp.QuoteMeta(b+"/Contents/"))
			}
		}
	}
	if restartOnLinux {
		for _, pat := range spec.linuxApp {
			addApp(pat)
		}
	}
	var pats []string
	if spec.cli != "" {
		pats = append(pats, cliPattern(spec.cli))
	}
	for _, n := range spec.node {
		pats = append(pats, regexp.QuoteMeta(n))
	}
	for _, sc := range spec.sidecar {
		if sc != spec.cli {
			pats = append(pats, cliPattern(sc))
		}
	}
	for _, pat := range pats {
		for pid, p := range pidsMatching(pat) {
			cmd := p.cmd
			if seen[pid] || strings.Contains(cmd, ".app/Contents/") || skipped(spec, cmd) || strings.Contains(cmd, "pgrep") {
				continue
			}
			seen[pid] = true
			out = append(out, forceProc{pid: pid, cli: interactive(cmd) && !sidecarOf(spec, cmd), start: p.start})
		}
	}
	return out
}

// sidecarOf says whether command line cmd is one of spec's sidecars
// serving in the background: its program is named so (a path's last part,
// .exe aside) and it runs a background subcommand (serve). OpenCode's
// TUI, opencode with no subcommand, is no sidecar.
func sidecarOf(spec killSpec, cmd string) bool {
	if len(spec.sidecar) == 0 || interactive(cmd) {
		return false
	}
	l := lowerSlash(cmd)
	for _, sc := range spec.sidecar {
		n := strings.ToLower(sc)
		for _, b := range background {
			if !strings.HasPrefix(b, " ") {
				continue
			}
			// the program itself, bare, quoted or as a path's last part
			for _, form := range []string{n + b, n + `"` + b, n + ".exe" + b, n + `.exe"` + b} {
				if strings.HasPrefix(l, form) || strings.HasPrefix(l, `"`+form) || strings.Contains(l, "/"+form) {
					return true
				}
			}
		}
	}
	return false
}
