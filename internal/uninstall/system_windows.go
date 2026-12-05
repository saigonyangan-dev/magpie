package uninstall

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"

	"github.com/yetone/magpie/internal/appdir"
)

// unregisterScheme takes out the URL handlers the app registered while
// they open exe, or an exe that is gone. A relay build also takes out a
// magpie:// handler left pointing at this exe.
func unregisterScheme(exe string) error {
	errs := []error{removeSchemeKey(schemeKey, exe), removeSchemeKey(`Software\Classes\ccswitch`, exe)}
	for _, key := range extraSchemeKeys() {
		errs = append(errs, removeSchemeKey(key, exe))
	}
	return errors.Join(errs...)
}

func removeSchemeKey(key, exe string) error {
	k, err := registry.OpenKey(registry.CURRENT_USER, key+`\shell\open\command`, registry.QUERY_VALUE)
	if err != nil {
		// no command subkey: our own scheme key is still ours to remove
		if key != schemeKey {
			return nil
		}
		return deleteSchemeTree(key)
	}
	v, _, _ := k.GetStringValue("")
	k.Close()
	if run, _, ok := strings.Cut(strings.TrimPrefix(v, `"`), `"`); ok && !strings.EqualFold(filepath.Clean(run), filepath.Clean(exe)) {
		if _, err := os.Stat(run); err == nil {
			return nil // another magpie's
		}
	}
	return deleteSchemeTree(key)
}

func deleteSchemeTree(key string) error {
	for _, sub := range []string{`\shell\open\command`, `\shell\open`, `\shell`, `\DefaultIcon`, ``} {
		if err := registry.DeleteKey(registry.CURRENT_USER, key+sub); err != nil && err != registry.ErrNotExist {
			return err
		}
	}
	return nil
}

// webData is WebView2's profile of an installed magpie: %APPDATA%\<exe
// name>, and the one a magpie installed from a download keeps under the
// download's name (appdir.WebView, update.Settle). Portable, it is in the
// data folder already.
func webData() []string {
	if appdir.Portable() != "" {
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return nil
	}
	return profiles(appdir.Getenv("APPDATA"), filepath.Base(exe), appdir.WebView())
}

// profiles is webData's folders in appData: the exe's own and the noted
// one, each only where WebView2 made it (its EBWebView inside). A note
// naming a folder anywhere else is not followed.
func profiles(appData, exeName, noted string) []string {
	if appData == "" {
		return nil
	}
	var out []string
	// the profile named after this exe, even before WebView2 has written
	// EBWebView into it (a start that stopped short still leaves the folder)
	if own := filepath.Join(appData, exeName); dirExists(own) {
		out = append(out, own)
	}
	if noted == "" || !strings.EqualFold(filepath.Clean(filepath.Dir(noted)), filepath.Clean(appData)) {
		return out
	}
	if len(out) > 0 && strings.EqualFold(filepath.Clean(out[0]), filepath.Clean(noted)) {
		return out
	}
	if _, err := os.Stat(filepath.Join(noted, "EBWebView")); err != nil {
		return out
	}
	return append(out, noted)
}

func dirExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}
