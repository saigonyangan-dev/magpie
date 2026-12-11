//go:build !windows

package agent

// uninstallDirs: only Windows keeps a list of where programs are
// installed.
func uninstallDirs(func(displayName string) bool) []string { return nil }
