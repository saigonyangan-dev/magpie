//go:build windows

package agent

import (
	"os"
	"strings"
	"sync"
	"time"

	"golang.org/x/sys/windows/registry"

	"github.com/yetone/magpie/internal/proc"
)

// uninstallEntry is one entry of Windows' list of installed programs: its
// DisplayName and the folder it gives.
type uninstallEntry struct{ display, dir string }

// uninstallKept is the last reading of the list, kept for uninstallFresh:
// each card's detect asks it, and a page's render asks for several.
var uninstallKept struct {
	sync.Mutex
	entries []uninstallEntry
	at      time.Time
}

const uninstallFresh = 60 * time.Second

// uninstallDirs are the folders Windows' list of installed programs (the
// Uninstall keys under HKCU and HKLM, 64- and 32-bit) gives for the
// entries whose DisplayName match says yes to: InstallLocation, else (none,
// or a folder no longer there) the folder of the exe DisplayIcon or
// UninstallString names. Absolute, cleaned and each once. Nothing in a
// test binary testenv isolated.
func uninstallDirs(match func(displayName string) bool) []string {
	if proc.Isolated() {
		return nil
	}
	var dirs []string
	for _, e := range uninstallEntries() {
		if match(e.display) {
			dirs = append(dirs, e.dir)
		}
	}
	return cleanDirs(dirs)
}

func uninstallEntries() []uninstallEntry {
	uninstallKept.Lock()
	defer uninstallKept.Unlock()
	if !uninstallKept.at.IsZero() && time.Since(uninstallKept.at) < uninstallFresh {
		return uninstallKept.entries
	}
	var out []uninstallEntry
	for _, hive := range []registry.Key{registry.CURRENT_USER, registry.LOCAL_MACHINE} {
		for _, root := range []string{`Software\Microsoft\Windows\CurrentVersion\Uninstall`, `Software\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall`} {
			k, err := registry.OpenKey(hive, root, registry.READ)
			if err != nil {
				continue
			}
			names, _ := k.ReadSubKeyNames(-1)
			for _, name := range names {
				entry, err := registry.OpenKey(k, name, registry.QUERY_VALUE)
				if err != nil {
					continue
				}
				if display := regString(entry, "DisplayName"); display != "" {
					out = append(out, uninstallEntry{display, uninstallEntryDir(entry)})
				}
				entry.Close()
			}
			k.Close()
		}
	}
	uninstallKept.entries, uninstallKept.at = out, time.Now()
	return out
}

// uninstallEntryDir is the folder an entry gives: its InstallLocation
// when that folder is there, else the folder of DisplayIcon's or
// UninstallString's exe that is there, else the first one named.
func uninstallEntryDir(entry registry.Key) string {
	cands := []string{
		regString(entry, "InstallLocation"),
		registeredExeDir(regString(entry, "DisplayIcon")),
		registeredExeDir(regString(entry, "UninstallString")),
	}
	first := ""
	for _, d := range cands {
		if d = strings.Trim(strings.TrimSpace(d), `"`); d == "" {
			continue
		}
		if first == "" {
			first = d
		}
		if st, err := os.Stat(d); err == nil && st.IsDir() {
			return d
		}
	}
	return first
}

// regString reads a string value, a REG_EXPAND_SZ one with its
// %variables% expanded (%LOCALAPPDATA%\Programs\…).
func regString(k registry.Key, name string) string {
	v, typ, err := k.GetStringValue(name)
	if err != nil {
		return ""
	}
	if typ == registry.EXPAND_SZ {
		if x, err := registry.ExpandString(v); err == nil {
			v = x
		}
	}
	return v
}
