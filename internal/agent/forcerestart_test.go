package agent

import (
	"context"
	"sort"
	"testing"
)

// After Connect, every running copy of the agent is ended: its desktop app
// (opened again) and its CLI, but not another agent's or the Claude
// desktop app's own Claude Code.
func TestForceRestartFindsCopiesWindows(t *testing.T) {
	wasWin, wasMac, wasLinux, wasProcs, wasEnd := restartOnWindows, restartOnMac, restartOnLinux, winProcs, winEnd
	t.Cleanup(func() {
		restartOnWindows, restartOnMac, restartOnLinux, winProcs, winEnd = wasWin, wasMac, wasLinux, wasProcs, wasEnd
	})
	restartOnWindows, restartOnMac, restartOnLinux = true, false, false
	all := map[string][]winProc{
		"claude.exe": {
			{pid: 10, image: `C:\Users\u\.local\bin\claude.exe`, cmd: `claude`},
			{pid: 11, image: `C:\Users\u\AppData\Local\AnthropicClaude\app-1.0\claude.exe`},
			{pid: 12, image: `C:\Users\u\AppData\Roaming\Claude\claude-code\2.1\claude.exe`},
		},
		"node.exe": {
			{pid: 20, image: `C:\nodejs\node.exe`, cmd: `node C:\npm\node_modules\@anthropic-ai\claude-code\cli.js`},
			{pid: 21, image: `C:\nodejs\node.exe`, cmd: `node C:\npm\node_modules\@google\gemini-cli\dist\index.js`},
		},
		"codex.exe": {
			{pid: 30, image: `C:\npm\node_modules\@openai\codex\vendor\codex.exe`, cmd: `codex.exe`},
			{pid: 31, image: `C:\npm\node_modules\@openai\codex\vendor\codex.exe`, cmd: `codex.exe app-server`},
			{pid: 32, image: `C:\Program Files\WindowsApps\OpenAI.Codex_1\app\resources\codex.exe`, parent: 40, cmd: `codex.exe app-server`},
		},
		"ChatGPT.exe": {
			{pid: 40, parent: 1, image: `C:\Program Files\WindowsApps\OpenAI.Codex_1\app\ChatGPT.exe`},
			{pid: 41, parent: 40, image: `C:\Program Files\WindowsApps\OpenAI.Codex_1\app\ChatGPT.exe`},
			{pid: 42, parent: 1, image: `C:\Program Files\WindowsApps\OpenAI.ChatGPT_1\ChatGPT.exe`},
		},
	}
	winProcs = func(name string) []winProc { return all[name] }
	pids := func(ps []forceProc) (out []int, app, cli bool) {
		for _, p := range ps {
			out = append(out, p.pid)
			app = app || p.app
			cli = cli || p.cli
		}
		sort.Ints(out)
		return
	}
	got, app, cli := pids(findForce(forceSpecs["claude"]))
	if len(got) != 2 || got[0] != 10 || got[1] != 20 || app || !cli {
		t.Errorf("claude: %v app %v cli %v, want [10 20] cli only", got, app, cli)
	}
	got, app, cli = pids(findForce(forceSpecs["codex"]))
	if len(got) != 5 || got[0] != 30 || got[4] != 41 || !app || !cli {
		t.Errorf("codex: %v app %v cli %v, want [30 31 32 40 41] app and cli", got, app, cli)
	}
	got, _, cli = pids(findForce(forceSpecs["claude-desktop"]))
	if len(got) != 1 || got[0] != 11 || cli {
		t.Errorf("claude-desktop: %v, want [11]", got)
	}
	var ended []int
	winEnd = func(pid int) error {
		ended = append(ended, pid)
		delete(all, "node.exe")
		delete(all, "claude.exe")
		return nil
	}
	r := ForceRestart(context.Background(), "claude")
	if r.Ended != 2 || !r.CLI || r.App {
		t.Errorf("ForceRestart(claude) = %+v", r)
	}
	if r := ForceRestart(context.Background(), "zcode"); r.Ended != 0 {
		t.Errorf("zcode reads its config live and is never ended: %+v", r)
	}
}

// A CLI's background server (Codex's app-server) is ended but opens no
// terminal.
func TestForceRestartBackgroundOnly(t *testing.T) {
	if interactive("codex app-server --listen") || !interactive("codex") || !interactive(`C:\x\claude.exe --resume`) {
		t.Error("interactive")
	}
}
