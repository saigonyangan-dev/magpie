package cli

import "fmt"

// diagWindowArgs reports whether args is the hidden window diagnostic.
// The action is empty for a report, or minimize, restore, hide, or show.
func diagWindowArgs(args []string) (action string, ok bool, err error) {
	if len(args) == 0 || args[0] != "--diag-window" {
		return "", false, nil
	}
	if len(args) == 1 {
		return "", true, nil
	}
	if len(args) != 2 {
		return "", true, fmt.Errorf("usage: RelayLauncher.exe --diag-window [minimize|restore|hide|show|drag]")
	}
	switch args[1] {
	case "minimize", "restore", "hide", "show", "drag":
		return args[1], true, nil
	default:
		return "", true, fmt.Errorf("unknown --diag-window action %q", args[1])
	}
}
