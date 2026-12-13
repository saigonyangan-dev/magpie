package relayhome

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/yetone/magpie/internal/agent"
	"github.com/yetone/magpie/internal/caps"
	"github.com/yetone/magpie/internal/gateway"
	"github.com/yetone/magpie/internal/settings"
	"github.com/yetone/magpie/internal/x6harness"
)

// Choice is one row in the model or effort menu.
type Choice struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// Card is one agent on the main screen.
type Card struct {
	ID          string   `json:"id"`
	Agent       string   `json:"agent"`
	Name        string   `json:"name"`
	Icon        string   `json:"icon"`
	Kind        string   `json:"kind"`
	Shared      bool     `json:"shared,omitempty"`
	Installed   bool     `json:"installed"`
	Version     string   `json:"version,omitempty"`
	Download    string   `json:"download,omitempty"`
	Wired       bool     `json:"wired"`
	Drift       bool     `json:"drift,omitempty"`
	DriftDetail string   `json:"driftDetail,omitempty"`
	Model       string   `json:"model,omitempty"`
	ModelLabel  string   `json:"modelLabel,omitempty"`
	Models      []Choice `json:"models,omitempty"`
	Effort      string   `json:"effort,omitempty"`
	EffortLabel string   `json:"effortLabel,omitempty"`
	Efforts     []Choice `json:"efforts,omitempty"`
	Fast        *bool    `json:"fast,omitempty"`
	// Variant says which of an agent with both a CLI and a desktop app on
	// one config is installed: "cli", "app" or "both" (OpenCode). Each one
	// found has its own version beside it.
	Variant    string `json:"variant,omitempty"`
	CLIVersion string `json:"cliVersion,omitempty"`
	AppVersion string `json:"appVersion,omitempty"`
	// Restore is false when disconnect would not put a config back
	// (Cherry Studio's database is only read).
	Restore bool   `json:"restore"`
	Link    string `json:"link,omitempty"`
}

// Home is the header and the cards.
type Home struct {
	Version       string `json:"version"`
	Gateway       string `json:"gateway"`
	Console       string `json:"console"`
	Banner        string `json:"banner,omitempty"`
	Revision      string `json:"revision,omitempty"`
	RulesRevision string `json:"rulesRevision,omitempty"`
	RulesSource   string `json:"rulesSource,omitempty"`
	Cards         []Card `json:"cards"`
	// RestoreOnQuit: quitting puts the agents back, the next start connects them again
	RestoreOnQuit bool `json:"restoreOnQuit"`
}

// Build reads each spec from the agents installed here.
func Build(version string, session x6harness.Status) Home {
	line, err := x6harness.LineByID(session.Line)
	console := "https://console.x6.ai"
	if err == nil && line.Console != "" {
		console = line.Console
	}
	rev, banner := Notice()
	rulesRev, rulesSrc, _ := caps.Status()
	h := Home{Version: version, Gateway: gateway.URL(), Console: console, Revision: rev, Banner: banner, RulesRevision: rulesRev, RulesSource: rulesSrc, RestoreOnQuit: settings.Load().RestoresOnQuit()}
	codex, codexErr := agent.Find("codex")
	app := codexErr == nil && (agent.CodexAppInstalled() || codex.HasApp())
	cli := codexErr == nil && codex.BinPath() != ""
	for _, s := range Specs() {
		if s.ID == "codex-app" && !app && cli {
			continue
		}
		if s.ID == "codex" && app {
			// One config: the app's card stands for both.
			continue
		}
		if s.ID == "codex-app" && !app && !cli {
			h.Cards = append(h.Cards, absent(s))
			continue
		}
		if s.ID == "codex" && !cli && !app {
			continue
		}
		h.Cards = append(h.Cards, cardFor(s))
	}
	return h
}

func absent(s Spec) Card {
	return Card{
		ID: s.ID, Agent: AgentID(s), Name: s.Name, Icon: s.Icon, Kind: s.Kind, Shared: s.Shared,
		Download: s.Download, Restore: s.Config == "fields",
	}
}

func cardFor(s Spec) Card {
	c := absent(s)
	a, err := agent.Find(AgentID(s))
	if err != nil {
		return c
	}
	switch {
	case s.ID == "grok":
		// The CLI lives under ~/.grok/bin (or Homebrew's grok-build) before
		// it has written a config. A config alone is not the program: the
		// ~/.grok/config.toml that connecting writes, or one left behind
		// after uninstall, made the card Connected with nothing to open.
		c.Installed = grokProgram() || a.BinPath() != ""
		c.Version = a.InstalledVersion()
	case s.ID == "qoder-cn":
		// The card is the CLI, qoderclicn. ~/.qoder-cn (the desktop app's
		// status file, or a settings.json left behind) is no sign of it:
		// with that alone the card read Connected and Open failed with
		// command not found.
		c.Installed = a.BinPath() != "" || a.InstalledVersion() != ""
		c.Version = a.InstalledVersion()
	case s.ID == "zcode":
		// The program, found by the lookup its 打开 button uses
		// (agent.ZCodeProgram): ~/.zcode, which connecting writes and an
		// uninstall leaves, is no sign of it.
		c.Installed = zcodeProgram()
		c.Version = a.AppVersion()
	case s.ID == "opencode":
		// The CLI and the desktop app (OpenCode, OpenCode Beta/Dev, OpenCode
		// (Rune)) are told apart: the card says which is here, each with
		// its version. Either one is OpenCode installed: they read one
		// ~/.config/opencode, so one Connect covers both.
		o := agent.OpenCodeInstalled(a)
		c.Installed = o.CLI || o.App
		c.Variant = o.Variant()
		c.CLIVersion, c.AppVersion = o.CLIVersion, o.AppVersion
		c.Version = o.CLIVersion
		if c.Version == "" {
			c.Version = o.AppVersion
		}
	case s.ID == "codex-app":
		c.Installed = agent.CodexAppInstalled() || a.HasApp()
		c.Version = a.AppVersion()
	case s.ID == "workbuddy":
		// WorkBuddy.app is not in desktopApps, so HasApp does not see it.
		// Detected reads the bundle on a Mac (com.tencent.workbuddy.mac,
		// in /Applications or ~/Applications, or where Spotlight has it)
		// and WorkBuddy.exe on Windows (default folders, then the folder
		// its installer registered), the lookups opening it uses.
		c.Installed = a.Detected() || a.HasApp()
		c.Version = a.AppVersion()
	case s.ID == "claude-desktop":
		// Windows: the Store package is not an exe under Programs.
		// Detected reads the AppX registration; HasApp reads the same.
		// macOS: HasApp reads Claude.app (com.anthropic.claudefordesktop)
		// in /Applications, ~/Applications, or one folder down.
		c.Installed = a.Detected() || a.HasApp()
		c.Version = a.AppVersion()
		if c.Version == "" {
			c.Version = a.InstalledVersion()
		}
	case s.Kind == "app" && s.Config == "link":
		c.Installed = true
		c.Version = a.AppVersion()
	case s.Kind == "app":
		c.Installed = a.HasApp() || a.AppVersion() != ""
		c.Version = a.AppVersion()
		// One config: the CLI alone is the agent installed too.
		if !c.Installed && s.Shared && a.BinPath() != "" {
			c.Installed = true
			c.Version = a.InstalledVersion()
		}
	default:
		c.Installed = !a.CLIMissing() && (a.BinPath() != "" || a.InstalledVersion() != "")
		c.Version = a.InstalledVersion()
		// One config: the desktop app alone is the agent installed too.
		if !c.Installed && s.Shared && a.HasApp() {
			c.Installed = true
			c.Version = a.AppVersion()
		}
	}
	if !c.Installed {
		c.Version = ""
		c.Variant, c.CLIVersion, c.AppVersion = "", "", ""
		return c
	}
	c.Wired = a.Wired()
	if d := a.DriftShown(); d != nil {
		c.Drift = true
		c.DriftDetail = d.Detail
	}
	if a.Added != nil {
		added, known := a.Added()
		if known {
			c.Wired = added
		}
	}
	if a.Import != nil && s.Config == "link" {
		c.Link = a.Import()
		c.Restore = false
	}
	vals := a.Values()
	if f := a.Field("model"); f != nil && f.Get != nil {
		c.Model = f.Get()
		if f.Options != nil {
			c.Models = choices(f.Options(vals))
		}
		c.ModelLabel = choiceLabel(c.Models, c.Model)
	}
	if f := a.Field("effort"); f != nil && f.Get != nil && c.Wired {
		c.Effort = f.Get()
		if f.Options != nil {
			c.Efforts = choices(f.Options(vals))
		}
		c.EffortLabel = choiceLabel(c.Efforts, c.Effort)
	}
	if s.Fast && c.Installed {
		on := agent.CodexFastOn(a.Path)
		c.Fast = &on
	}
	return c
}

// ErrNoCommand is what opening a CLI card says when its program is not
// here: name is the card's, bin the command it runs ("" when the agent
// finds its program by path only). It is not the desktop-only error,
// which the window itself never hits.
func ErrNoCommand(name, bin string) error {
	if bin == "" {
		return fmt.Errorf("%s: command not found. Install the CLI, or add it to PATH", name)
	}
	return fmt.Errorf("%s: command not found (%s). Install the CLI, or add it to PATH", name, bin)
}

func fileExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}

// grokProgram is xAI's grok CLI, which the installer puts under the grok
// home. A different program named grok is not this one.
func grokProgram() bool {
	var homes []string
	if h := os.Getenv("GROK_HOME"); h != "" {
		homes = append(homes, h)
	}
	if h, err := os.UserHomeDir(); err == nil && h != "" {
		homes = append(homes, filepath.Join(h, ".grok"))
	}
	for _, home := range homes {
		for _, name := range []string{"grok", "grok.exe"} {
			if fileExists(filepath.Join(home, "bin", name)) {
				return true
			}
		}
	}
	return false
}

// zcodeProgram is Zhipu's ZCode app: its default places (zcodePlaces),
// on Windows a folder its installer registered, on a Mac a ZCode.app
// Spotlight has. The same lookup opening it uses.
func zcodeProgram() bool { return agent.ZCodeProgram() != "" }

// zcodePlaces are the installers' default places of ZCode's program.
func zcodePlaces() []string { return agent.ZCodePlaces() }

func choices(opts []agent.Option) []Choice {
	out := make([]Choice, 0, len(opts))
	for _, o := range opts {
		label := o.Label
		if label == "" {
			label = o.Value
		}
		if label == "" {
			label = "默认"
		}
		out = append(out, Choice{Value: o.Value, Label: label})
	}
	return out
}

func choiceLabel(opts []Choice, value string) string {
	for _, o := range opts {
		if o.Value == value {
			return o.Label
		}
	}
	return value
}
