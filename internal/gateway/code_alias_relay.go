//go:build relayonly

package gateway

import (
	"strings"

	"github.com/yetone/magpie/internal/provider"
)

// shownAlias is the id Claude Code is given for a relay model. A reasoning
// model is mythos-x6-<10 digits>: Claude Code 2.1.336 does not shorten it,
// and the capability string is keyed by that exact id, so its /model
// effort selector works. A model with no levels is anthropic/x6-<digits>.
// Neither says magpie or contains "claude-".
//
// Claude Desktop's Gateway menu does not use this id. Desktop 18.19841.1
// fills modelSelectorConfig in K8n from Dw/uJn, and uJn only attaches
// effort when the id matches /^(?:claude-)?(?:fable|mythos)(?:-|$)/ or a
// hosted-catalog id. Stock Magpie's mythos-magpie- ids take that prefix
// and the Gateway menu still has no effort control, so the relay build
// lists one row per reasoning_efforts level instead (effortVariants),
// "Model · High", id "<plain alias>:<level>". Desktop keeps that id
// (the word anthropic) and shows the name. askedAt forces the level.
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

// RelayAsked says id is a relay alias Claude Code or Desktop is shown
// (mythos-x6-<10 digits> or anthropic/x6-<10 digits>). The settings field
// holds that alias, not provider/model, and it is still one of the
// relay's models.
func RelayAsked(id string) bool {
	id = strings.TrimSuffix(strings.TrimSpace(id), "[1m]")
	n := aliasDigits(id)
	if len(n) != 10 {
		return false
	}
	return strings.HasPrefix(id, "mythos-x6-") || strings.HasPrefix(id, "anthropic/x6-")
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
