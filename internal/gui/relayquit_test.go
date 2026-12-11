//go:build relayonly

package gui

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yetone/magpie/internal/agent"
)

// The start's restart and a Reconnect clicked meanwhile don't both end and
// open the same agent.
func TestRelayRestartOneAtATime(t *testing.T) {
	a := &agent.Agent{ID: "test-restart-guard"}
	release := make(chan struct{})
	var calls atomic.Int32
	slow := func(context.Context, string) agent.Restarted {
		calls.Add(1)
		<-release
		return agent.Restarted{}
	}
	relayRestartWith(a, slow)
	relayRestartWith(a, slow)
	time.Sleep(100 * time.Millisecond)
	close(release)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if _, busy := restarting.Load(a.ID); !busy {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if n := calls.Load(); n != 1 {
		t.Errorf("restarted %d times, want 1", n)
	}
	if _, busy := restarting.Load(a.ID); busy {
		t.Error("guard not released")
	}
}

// A CLI started again opens in the folder the ended one ran in, on macOS
// and Linux.
func TestInDir(t *testing.T) {
	if got := inDir("'/bin/codex'", "/home/u/my proj", "darwin"); got != `cd '/home/u/my proj' && '/bin/codex'` {
		t.Error(got)
	}
	if got := inDir("& 'C:\\codex.exe'", `C:\x`, "windows"); got != "& 'C:\\codex.exe'" {
		t.Error(got)
	}
	if got := inDir("'/bin/codex'", "", "linux"); got != "'/bin/codex'" {
		t.Error(got)
	}
}
