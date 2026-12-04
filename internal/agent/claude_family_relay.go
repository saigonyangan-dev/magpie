//go:build relayonly

package agent

import (
	"strings"

	"github.com/yetone/magpie/internal/catalog"
)

// relayFamilyModel is the relay model a Claude Code built-in alias should
// name: opus, sonnet, haiku or fable, from the models the relay listed.
// "" when that family is not in the list, and the usual follow applies.
func relayFamilyModel(tier string) string {
	return pickFamily(tier, sharedModels("claude"))
}

func pickFamily(tier string, models []catalog.Model) string {
	needle := "claude-" + strings.ToLower(tier) + "-"
	best := ""
	for _, m := range models {
		id := strings.ToLower(m.ID)
		if !strings.Contains(id, needle) {
			continue
		}
		if best == "" || familyBetter(id, best) {
			best = m.ID
		}
	}
	return best
}

// familyBetter prefers an undated id, then the longer one, so
// claude-opus-5-5 wins over claude-opus-4 and a dated snapshot.
func familyBetter(id, best string) bool {
	dated := func(s string) bool {
		i := strings.LastIndex(s, "-")
		return i >= 0 && len(s)-i == 9 && strings.Trim(s[i+1:], "0123456789") == ""
	}
	if dated(best) && !dated(id) {
		return true
	}
	if dated(id) && !dated(best) {
		return false
	}
	return id > best
}
