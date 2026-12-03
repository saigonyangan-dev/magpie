package agent

import (
	"net/url"
	"strings"

	"github.com/yetone/magpie/internal/edit"
	"github.com/yetone/magpie/internal/gateway"
)

// MarkWritten has every TOML, YAML and dotenv line magpie writes that
// points an agent at it carry a comment saying so and how to undo it
// (lineNote). A Codex left with openai_base_url on a gateway that no
// longer ran, after magpie's folders were deleted by hand, failed every
// turn with nothing in its config naming magpie (Jevik_AI on X). Set by
// main; tests of an agent's exact bytes run without it.
func MarkWritten() { edit.Mark = lineNote }

func undoNote() string {
	return "Disconnect in " + productWord() + " or `" + commandName() + " uninstall` undoes it"
}

// lineNote is the note a config line gets, "" for one that isn't this
// build's: a URL on the gateway's port, and Codex's own keys that name it.
func lineNote(table, key, value string) string {
	switch {
	case table == "" && key == "model_provider" && value == magpieID:
		return "Codex on " + productWord() + "'s local gateway; " + undoNote() + ", or delete this line and the model line"
	case table == "" && key == "model_catalog_json" && (strings.Contains(value, magpieID) || strings.Contains(value, productWord())):
		return productWord() + "'s model list for Codex; " + undoNote() + ", or delete this line"
	case !onGateway(value):
		return ""
	case table == "model_providers."+magpieID:
		return "for Codex threads started on " + productWord() + "; unused while model_provider doesn't name " + productWord()
	case table == "":
		return "points at " + productWord() + "'s local gateway; " + undoNote() + ", or delete this line"
	}
	return "points at " + productWord() + "'s local gateway; " + undoNote() + ", or remove this entry and pick another model"
}

// onGateway says whether v is a URL on the gateway's port: on loopback, or
// on the address a WSL distro reaches the host by.
func onGateway(v string) bool {
	if !strings.HasPrefix(v, "http://") && !strings.HasPrefix(v, "https://") {
		return false
	}
	u, err := url.Parse(v)
	if err != nil || u.Port() == "" {
		return false
	}
	for _, base := range []string{gateway.URL(), gateway.SavedURL()} {
		if b, err := url.Parse(base); err == nil && b.Port() == u.Port() {
			return true
		}
	}
	return false
}
