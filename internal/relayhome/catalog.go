// Package relayhome is the Relay Launcher main screen: one card per agent.
package relayhome

// Spec is one card on the main screen, in the order a customer sees them.
// Download is the vendor's own page, opened when the app is not installed.
// Config is how connecting it is undone: "fields" is the agent's own
// Connect and Disconnect, "link" is Cherry Studio's provider link (its
// database is not written here, so there is nothing to restore).
type Spec struct {
	ID       string
	Name     string
	Icon     string
	Kind     string // app or cli
	Download string
	Config   string
	// Same is the agent id whose config this card shares, when the card
	// id is not itself an agent (Codex's desktop app and its CLI).
	Same string
	Fast bool
}

// Specs is the list. Each one is an agent the signed rules know how to
// wire, and Disconnect puts its own files back. Cherry Studio is the
// exception: its official providers link is opened, and its database is
// only read. Grok Build and ZCode are installed apps on some machines
// and are not in the rules, so they are not cards.
func Specs() []Spec {
	return []Spec{
		{ID: "codex-app", Name: "Codex", Icon: "codex-color", Kind: "app", Same: "codex", Fast: true,
			Download: "https://chatgpt.com/codex", Config: "fields"},
		{ID: "claude-desktop", Name: "Claude", Icon: "claude-color", Kind: "app",
			Download: "https://claude.ai/download", Config: "fields"},
		{ID: "claude", Name: "Claude Code", Icon: "claudecode-color", Kind: "cli",
			Download: "https://claude.ai/download", Config: "fields"},
		{ID: "codex", Name: "Codex", Icon: "codex-color", Kind: "cli", Fast: true,
			Download: "https://chatgpt.com/codex", Config: "fields"},
		{ID: "antigravity", Name: "Antigravity", Icon: "antigravity-color", Kind: "app",
			Download: "https://antigravity.google/download", Config: "fields"},
		{ID: "workbuddy", Name: "WorkBuddy", Icon: "workbuddy-color", Kind: "app",
			Download: "https://www.codebuddy.cn/app/", Config: "fields"},
		{ID: "dsh", Name: "DeepSeek Harness", Icon: "deepseek-color", Kind: "app",
			Download: "https://github.com/deepseek-ai/deepseek-harness", Config: "fields"},
		{ID: "gemini", Name: "Gemini CLI", Icon: "geminicli-color", Kind: "cli",
			Download: "https://github.com/google-gemini/gemini-cli", Config: "fields"},
		{ID: "kimi", Name: "Kimi Code", Icon: "kimi", Kind: "cli",
			Download: "https://www.kimi.com/code/docs/", Config: "fields"},
		{ID: "opencode", Name: "OpenCode", Icon: "opencode", Kind: "cli",
			Download: "https://opencode.ai", Config: "fields"},
		{ID: "cherrystudio", Name: "Cherry Studio", Icon: "cherrystudio-color", Kind: "app",
			Download: "https://www.cherry-ai.com", Config: "link"},
	}
}

// AgentID is the agent whose config the card reads and writes.
func AgentID(s Spec) string {
	if s.Same != "" {
		return s.Same
	}
	return s.ID
}
