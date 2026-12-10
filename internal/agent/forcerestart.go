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
		winApp: []restartable{{winExe: "DeepSeek Harness.exe", win: func(image string) bool {
			return winBase(image, "DeepSeek Harness.exe")
		}}},
		cli: "dsh",
	},
	"gemini":   {cli: "gemini", node: []string{"@google/gemini-cli/"}},
	"kimi":     {cli: "kimi", node: []string{"kimi_cli", "kimi-cli"}},
	"opencode": {cli: "opencode", node: []string{"opencode-ai/"}},
	"grok":     {cli: "grok"},
	"cline":    {cli: "cline", node: []string{"node_modules/cline/"}},
	"qoder":    {cli: "qodercli", node: []string{"@qoder-ai/qodercli/"}},
	"qoder-cn": {cli: "qoderclicn", node: []string{"@qodercn-ai/qoderclicn/"}},
	"qwen":     {cli: "qwen", node: []string{"@qwen-code/qwen-code/"}},
	"droid":    {cli: "droid", node: []string{"@factory/cli/", "@factory-ai/"}},
	"hermes":   {cli: "hermes", node: []string{"hermes_cli", "hermes-agent"}},
	"pi":       {cli: "pi", node: []string{"@mariozechner/pi-coding-agent/"}},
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
}

// ForceRestart ends every running copy of agent id, desktop app and CLI,
// and opens the desktop app again when it was running.
func ForceRestart(ctx context.Context, id string) Restarted {
	spec, ok := forceSpecs[id]
	if !ok {
		return Restarted{}
	}
	ps := findForce(spec)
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
		}
	}
	r.Ended = endForce(ps)
	// wait for them to be gone, so the app's single-instance lock is free
	end := time.Now().Add(8 * time.Second)
	for time.Now().Before(end) && len(findForce(spec)) > 0 {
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
			fp := forceProc{pid: p.pid, app: true}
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
			add(forceProc{pid: p.pid, cli: interactive(p.cmd)})
		}
	}
	if len(spec.node) > 0 {
		for _, exe := range []string{"node.exe", "bun.exe", "python.exe", "pythonw.exe"} {
			for _, p := range winProcs(exe) {
				cmd := lowerSlash(p.cmd)
				for _, n := range spec.node {
					if strings.Contains(cmd, strings.ToLower(n)) && !skipped(spec, p.cmd) {
						add(forceProc{pid: p.pid, cli: interactive(p.cmd)})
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

// pidsMatching lists the pid and command line of each process a pgrep -f
// pattern matches. A var for tests.
var pidsMatching = func(pat string) map[int]string {
	if proc.Isolated() {
		return nil
	}
	out, _ := proc.Command("pgrep", "-f", pat).Output()
	ids := strings.Fields(string(out))
	if len(ids) == 0 {
		return nil
	}
	out, _ = proc.Command("ps", "-o", "pid=,command=", "-p", strings.Join(ids, ",")).Output()
	m := map[int]string{}
	for _, l := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		f, cmd, _ := strings.Cut(strings.TrimSpace(l), " ")
		if pid, err := strconv.Atoi(f); err == nil {
			m[pid] = strings.TrimSpace(cmd)
		}
	}
	return m
}

func findForceUnix(spec killSpec) []forceProc {
	var out []forceProc
	seen := map[int]bool{os.Getpid(): true, os.Getppid(): true}
	if spec.app != nil && restartOnMac {
		for _, b := range macBundles(*spec.app) {
			if spec.app.id != "" && bundleExecutable(b, spec.app.id) == "" {
				continue
			}
			for pid := range pidsMatching("^" + regexp.QuoteMeta(b+"/Contents/")) {
				if !seen[pid] {
					seen[pid] = true
					out = append(out, forceProc{pid: pid, app: true})
				}
			}
		}
	}
	var pats []string
	if spec.cli != "" {
		pats = append(pats, `(^|/)`+regexp.QuoteMeta(spec.cli)+`( |$)`)
	}
	for _, n := range spec.node {
		pats = append(pats, regexp.QuoteMeta(n))
	}
	for _, pat := range pats {
		for pid, cmd := range pidsMatching(pat) {
			if seen[pid] || strings.Contains(cmd, ".app/Contents/") || skipped(spec, cmd) || strings.Contains(cmd, "pgrep") {
				continue
			}
			seen[pid] = true
			out = append(out, forceProc{pid: pid, cli: interactive(cmd)})
		}
	}
	return out
}
