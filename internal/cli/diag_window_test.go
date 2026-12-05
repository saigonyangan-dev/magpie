package cli

import "testing"

func TestDiagWindowArgs(t *testing.T) {
	if _, ok, err := diagWindowArgs(nil); ok || err != nil {
		t.Fatal("no args")
	}
	if _, ok, err := diagWindowArgs([]string{"serve"}); ok || err != nil {
		t.Fatal("other command")
	}
	action, ok, err := diagWindowArgs([]string{"--diag-window"})
	if !ok || err != nil || action != "" {
		t.Fatalf("report: %q %v %v", action, ok, err)
	}
	for _, name := range []string{"minimize", "restore", "hide", "show", "drag"} {
		action, ok, err = diagWindowArgs([]string{"--diag-window", name})
		if !ok || err != nil || action != name {
			t.Fatalf("%s: %q %v %v", name, action, ok, err)
		}
	}
	if _, ok, err = diagWindowArgs([]string{"--diag-window", "quit"}); !ok || err == nil {
		t.Fatal("unknown action was accepted")
	}
	if _, ok, err = diagWindowArgs([]string{"--diag-window", "minimize", "now"}); !ok || err == nil {
		t.Fatal("extra argument was accepted")
	}
}
