package agent

import (
	"context"
	"path/filepath"
	"regexp"
	"sort"
	"testing"
	"time"
)

// At the launcher's start after a quit put the agents back, the desktop app
// is restarted, and a CLI only when it was started after the quit: one
// running since before already calls the gateway. With no quit time, or a
// start that can't be read, the CLI is left alone.
func TestForceRestartAtStartKeepsOlderCLIs(t *testing.T) {
	wasWin, wasMac, wasLinux, wasProcs, wasEnd, wasLaunch := restartOnWindows, restartOnMac, restartOnLinux, winProcs, winEnd, winLaunch
	t.Cleanup(func() {
		restartOnWindows, restartOnMac, restartOnLinux, winProcs, winEnd, winLaunch = wasWin, wasMac, wasLinux, wasProcs, wasEnd, wasLaunch
	})
	restartOnWindows, restartOnMac, restartOnLinux = true, false, false
	quit := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	fresh := func() map[string][]winProc {
		return map[string][]winProc{
			"codex.exe": {
				{pid: 30, image: `C:\npm\node_modules\@openai\codex\vendor\codex.exe`, cmd: `codex.exe`, start: quit.Add(-time.Hour)},
				{pid: 31, image: `C:\npm\node_modules\@openai\codex\vendor\codex.exe`, cmd: `codex.exe`, start: quit.Add(time.Minute)},
				{pid: 33, image: `C:\npm\node_modules\@openai\codex\vendor\codex.exe`, cmd: `codex.exe`},
			},
			"ChatGPT.exe": {
				{pid: 40, parent: 1, image: `C:\Program Files\WindowsApps\OpenAI.Codex_1\app\ChatGPT.exe`, start: quit.Add(-time.Hour)},
			},
		}
	}
	all := fresh()
	winProcs = func(name string) []winProc { return all[name] }
	var ended []int
	winEnd = func(pid int) error {
		ended = append(ended, pid)
		for k, ps := range all {
			var keep []winProc
			for _, p := range ps {
				if p.pid != pid {
					keep = append(keep, p)
				}
			}
			all[k] = keep
		}
		return nil
	}
	winLaunch = func(winProc) error { return nil }

	r := ForceRestartAtStart(context.Background(), "codex", quit)
	sort.Ints(ended)
	if len(ended) != 2 || ended[0] != 31 || ended[1] != 40 || !r.App || !r.CLI {
		t.Errorf("ended %v (%+v), want the app (40) and the CLI started after the quit (31)", ended, r)
	}

	all, ended = fresh(), nil
	r = ForceRestartAtStart(context.Background(), "codex", time.Time{})
	if len(ended) != 1 || ended[0] != 40 || r.CLI {
		t.Errorf("no quit time: ended %v (%+v), want the app only", ended, r)
	}
}

func TestStartedAfter(t *testing.T) {
	q := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		start, quit time.Time
		want        bool
	}{
		{q.Add(time.Minute), q, true},
		{q.Add(-time.Minute), q, false},
		{q.Add(500 * time.Millisecond), q, false}, // within ps's second
		{time.Time{}, q, false},
		{q.Add(time.Minute), time.Time{}, false},
	} {
		if got := startedAfter(c.start, c.quit); got != c.want {
			t.Errorf("startedAfter(%v, %v) = %v", c.start, c.quit, got)
		}
	}
}

func TestParsePSStart(t *testing.T) {
	now := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	m := parsePS("  101     05:07 /usr/local/bin/codex --resume\n 102 1-02:03:04 node /x/hermes chat\n 103 bad python3 hermes\n", now)
	if p := m[101]; p.cmd != "/usr/local/bin/codex --resume" || !p.start.Equal(now.Add(-(5*time.Minute + 7*time.Second))) {
		t.Errorf("101: %+v", p)
	}
	if p := m[102]; p.cmd != "node /x/hermes chat" || !p.start.Equal(now.Add(-(26*time.Hour + 3*time.Minute + 4*time.Second))) {
		t.Errorf("102: %+v", p)
	}
	if p := m[103]; p.cmd != "python3 hermes" || !p.start.IsZero() {
		t.Errorf("103: %+v", p)
	}
}

// The CLI's pattern takes the program, or the script an interpreter runs
// with flags before it, and not a command that only names a file like it.
func TestCLIPattern(t *testing.T) {
	re := regexp.MustCompile(cliPattern("hermes"))
	for cmd, want := range map[string]bool{
		"hermes":                                     true,
		"/home/u/.local/bin/hermes chat":             true,
		"python3.12 /home/u/.venv/bin/hermes":        true,
		"/usr/bin/python3 -u /opt/hermes/bin/hermes": true,
		"node --no-warnings /usr/lib/node_modules/hermes-agent/bin/hermes": true,
		"bun /x/hermes --flag":   true,
		"vim /tmp/hermes":        false,
		"python3 /tmp/hermes.py": false,
		"/usr/bin/hermesd":       false,
	} {
		if got := re.MatchString(cmd); got != want {
			t.Errorf("%q: %v, want %v", cmd, got, want)
		}
	}
}

func TestQuitRecordTakenOnce(t *testing.T) {
	dir := t.TempDir()
	was := quitRecordFile
	quitRecordFile = func() string { return filepath.Join(dir, "relay-quit.json") }
	t.Cleanup(func() { quitRecordFile = was })
	if _, ok := TakeQuitRecord(); ok {
		t.Fatal("record with no quit")
	}
	at := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	if err := SaveQuitRecord(QuitRecord{At: at, CodexFast: true}); err != nil {
		t.Fatal(err)
	}
	r, ok := TakeQuitRecord()
	if !ok || !r.At.Equal(at) || !r.CodexFast {
		t.Errorf("got %+v %v", r, ok)
	}
	if _, ok := TakeQuitRecord(); ok {
		t.Error("record used twice")
	}
}
