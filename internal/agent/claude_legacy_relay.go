//go:build relayonly

package agent

import (
	"encoding/json"
	"strings"
	"unicode"

	"github.com/yetone/magpie/internal/edit"
)

// dropLegacyAliases removes modelSettings entries a previous relay build
// wrote under magpie aliases (mythos-magpie-<n>, anthropic/magpie-<n>,
// magpie-<n>.anthropic.<model>). The ids are only ever ours.
func dropLegacyAliases(path string) error {
	raw, ok := edit.GetJSON(path, "modelSettings")
	if !ok || raw == "" {
		return nil
	}
	var per map[string]json.RawMessage
	if json.Unmarshal([]byte(raw), &per) != nil {
		return nil
	}
	var del []string
	for id := range per {
		if legacyMagpieAlias(id) {
			del = append(del, "modelSettings."+strings.ReplaceAll(id, ".", `\.`))
		}
	}
	if len(del) == 0 {
		return nil
	}
	return edit.DelJSON(path, del...)
}

func legacyMagpieAlias(id string) bool {
	id = strings.TrimSuffix(id, "[1m]")
	if rest, ok := strings.CutPrefix(id, "mythos-magpie-"); ok && tenDigits(rest) {
		return true
	}
	if rest, ok := strings.CutPrefix(id, "anthropic/magpie-"); ok && tenDigits(rest) {
		return true
	}
	rest, ok := strings.CutPrefix(id, "magpie-")
	if !ok {
		return false
	}
	n, after, ok := strings.Cut(rest, ".anthropic.")
	return ok && tenDigits(n) && after != ""
}

func tenDigits(s string) bool {
	if len(s) != 10 {
		return false
	}
	for _, r := range s {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}
