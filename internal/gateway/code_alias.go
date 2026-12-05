//go:build !relayonly

package gateway

// shownAlias is the id Claude Desktop is shown when the model's own id
// isn't a Claude model it knows: a hash, stable as the catalog changes.
func shownAlias(id string, effort bool) string {
	if effort {
		return desktopEffortAlias + aliasNumber(id)
	}
	return desktopAlias + aliasNumber(id)
}

// claudeShapedAlias keeps a Claude model listed as magpie-<n>.anthropic.<model>
// so Desktop reads it as that Claude model.
func claudeShapedAlias() bool { return true }

// CodeAlias is empty outside a relay build: Claude Code is given the
// catalog id.
func CodeAlias(string) string { return "" }

// relayAliasLookup resolves nothing outside a relay build.
func relayAliasLookup(string) (string, bool) { return "", false }

// RelayAsked reports nothing outside a relay build.
func RelayAsked(string) bool { return false }
