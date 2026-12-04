//go:build relayonly

package gateway

import (
	"strings"

	"github.com/yetone/magpie/internal/provider"
)

// shownAlias is the id Claude Desktop's gateway menu uses for the effort
// picker. Desktop 18.19841.1 (app.asar, .vite/build/index.chunk-CLOnYsav.js)
// sets each menu row's thinking from Dw, which calls HXn, which falls
// through to uJn: the table Xqn[JC(id)], or Yqn when Zqn matches. Zqn is
// /^(?:claude-)?(?:fable|mythos)(?:-|$)/ and Yqn is low, medium, high,
// xhigh, max (high recommended, thinking left on). JC only lowercases and
// strips a Bedrock prefix and a date, so a readable x6- slug is neither a
// table key nor a Zqn match and the menu has no effort control. A reasoning
// model is mythos-x6-<10 digits>: Zqn matches, it does not say magpie, and
// it does not contain a name Claude Code 2.1.336 would shorten and then
// look up in its own "no effort" table. A model with no levels is
// anthropic/x6-<digits>, which Desktop keeps (the word anthropic in Zb,
// managedConfigSchemas.js) and which uJn leaves without a picker. The same
// build copies a row's behaves_as onto behavesAs only when uJn(id) is
// empty, so this id does not need that field. The picker is Yqn's fixed
// set, not the vendor's reasoning_efforts; applyListedEffort fits the
// chosen level to the model's list.
func shownAlias(id string, effort bool) string {
	n := aliasNumber(id)
	if effort {
		return "mythos-x6-" + n
	}
	return "anthropic/x6-" + n
}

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
	for _, e := range provider.Catalog() {
		if e.ID == ref {
			return DesktopID(e)
		}
	}
	return ""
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
