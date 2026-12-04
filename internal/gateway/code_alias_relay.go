//go:build relayonly

package gateway

import (
	"strings"

	"github.com/yetone/magpie/internal/provider"
)

// shownAlias is a readable id with no "magpie" and no "claude-" substring.
// Claude Code 2.1.336 shortens an id that contains claude-sonnet-4-5 (and
// the other names it knows) and then ignores a capability stored on the
// long id. The slug is the model, plus four digits of the stable hash so
// two entries of one model stay apart.
func shownAlias(id string, _ bool) string { return relayAliasID(id) }

// claudeShapedAlias is off: embedding the Claude model name is what makes
// Claude Code use its own table instead of the vendor's levels.
func claudeShapedAlias() bool { return false }

// CodeAlias is the id Claude Code is given for a relay model, the same one
// Desktop is shown and the capability string names.
func CodeAlias(ref string) string {
	ref = strings.TrimSuffix(ref, "[1m]")
	if !strings.Contains(ref, "/x6-relay/") && !strings.HasPrefix(ref, "x6-relay/") {
		return ""
	}
	return relayAliasID(ref)
}

func relayAliasID(id string) string {
	raw := strings.TrimPrefix(id, "relay-launcher/")
	raw = strings.TrimPrefix(raw, "x6-relay/")
	raw = strings.ToLower(raw)
	raw = strings.ReplaceAll(raw, "claude-", "")
	var b strings.Builder
	dash := false
	for _, r := range raw {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
			dash = false
			continue
		}
		if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	s := strings.Trim(b.String(), "-")
	if s == "" {
		s = aliasNumber(id)
	}
	n := aliasNumber(id)
	if len(n) > 4 {
		n = n[len(n)-4:]
	}
	return "x6-" + s + "-" + n
}

// relayAliasLookup is the catalog id an x6- alias stands for, including a
// second-tier id (the slug plus that tier's number).
func relayAliasLookup(asked string) (string, bool) {
	asked = strings.TrimSuffix(strings.ToLower(asked), "[1m]")
	if !strings.HasPrefix(asked, "x6-") {
		return "", false
	}
	for _, e := range provider.Catalog() {
		if relayAliasID(e.ID) == asked {
			return e.ID, true
		}
		for _, t := range DesktopTierNames {
			if desktopTierAlias(e, t) == asked {
				return e.ID, true
			}
		}
	}
	return "", false
}
