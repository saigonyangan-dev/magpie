//go:build relayonly

package gateway

import (
	"slices"
	"strings"

	"github.com/yetone/magpie/internal/provider"
)

// effortVariants is one desktop row per reasoning level the vendor listed.
// Desktop 18.19841.1 builds the chat menu in K8n (index.chunk-CLOnYsav.js)
// and will attach thinking from uJn only when the id matches
// /^(?:claude-)?(?:fable|mythos)(?:-|$)/ or a hosted-catalog id. Stock
// Magpie's mythos-magpie ids take that prefix and the Gateway menu still
// has no effort control, and Desktop 18's model fetch (session.fetch,
// Electron user agent, anthropic-version) was not recognized, so the ids
// that would have matched never arrived. The menu does show display_name.
// A row per level is the choice: "Fable 5.2 Discount · High". The id is
// the plain alias plus ":<level>", which askedAt already forces.
func effortVariants(e provider.Entry) []string {
	var out []string
	seen := map[string]bool{}
	for _, level := range e.Efforts {
		level = strings.ToLower(strings.TrimSpace(level))
		if level == "" || level == "none" || level == "off" || seen[level] {
			continue
		}
		if !slices.Contains(provider.MemberEfforts, level) {
			continue
		}
		seen[level] = true
		out = append(out, level)
	}
	return out
}
