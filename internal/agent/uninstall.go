package agent

import (
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

// uninstallLookup is uninstallDirs, a var so a test stands in for the
// machine's registry.
var uninstallLookup = uninstallDirs

// uninstallNameIs says whether an Uninstall entry's DisplayName is the
// product named by one of names (lowercase, no spaces: "workbuddy",
// "workbuddyai", "zcode", "cherrystudio"). A version, an architecture or a
// parenthesised note after the name ("WorkBuddy 5.6.0", "Cherry Studio
// 1.5.3 (only current user)", "ZCode x64") is no part of it; any other word
// is another product ("ZCode Helper Tools", "Cherry Picker", "WorkBuddy AI"
// when "workbuddy" is asked for), so it doesn't match.
func uninstallNameIs(display string, names ...string) bool {
	fields := strings.Fields(strings.ToLower(display))
	var kept []string
	paren := 0
	for _, f := range fields {
		if paren > 0 || strings.HasPrefix(f, "(") {
			paren += strings.Count(f, "(") - strings.Count(f, ")")
			continue
		}
		if uninstallQualifier(f) {
			continue
		}
		kept = append(kept, f)
	}
	got := strings.Join(kept, "")
	if got == "" {
		return false
	}
	for _, n := range names {
		if got == strings.ReplaceAll(strings.ToLower(n), " ", "") {
			return true
		}
	}
	return false
}

// uninstallQualifier is a word of a DisplayName that is no part of the
// product's name: a version ("5.6.0", "v1.2"), an architecture, a bitness.
func uninstallQualifier(f string) bool {
	f = strings.Trim(f, "-–,")
	switch f {
	case "", "x64", "x86", "arm64", "amd64", "64-bit", "32-bit", "64bit", "32bit":
		return true
	}
	v := strings.TrimPrefix(f, "v")
	if v == "" || !unicode.IsDigit(rune(v[0])) {
		return false
	}
	return strings.Contains(v, ".") || strings.Trim(v, "0123456789") == ""
}

// notTheProgram says an exe's name is an installer's, an updater's or a
// helper's, never the app itself: "Uninstall WorkBuddy.exe",
// "unins000.exe", "Update.exe", "WorkBuddy Helper.exe", crashpad_handler,
// Squirrel's and elevate.exe.
func notTheProgram(exe string) bool {
	base := strings.ToLower(filepath.Base(exe))
	for _, w := range []string{"uninstall", "unins", "update", "helper", "crashpad", "squirrel", "elevate"} {
		if strings.Contains(base, w) {
			return true
		}
	}
	return false
}

// cleanDirs keeps the absolute folders of dirs, each cleaned and once
// (case aside, as Windows' paths are).
func cleanDirs(dirs []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, d := range dirs {
		d = strings.Trim(strings.TrimSpace(d), `"`)
		if d == "" || !filepath.IsAbs(d) {
			continue
		}
		if abs, err := filepath.Abs(d); err == nil {
			d = abs
		}
		d = filepath.Clean(d)
		k := strings.ToLower(d)
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, d)
	}
	return out
}

// dirsWith keeps the folders of dirs that hold the file name.
func dirsWith(dirs []string, name string) []string {
	var out []string
	for _, d := range dirs {
		if st, err := os.Stat(filepath.Join(d, name)); err == nil && st.Mode().IsRegular() {
			out = append(out, d)
		}
	}
	return out
}
