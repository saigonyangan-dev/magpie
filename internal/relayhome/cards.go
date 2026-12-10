package relayhome

import (
	"os"
	"path/filepath"

	"github.com/yetone/magpie/internal/agent"
	"github.com/yetone/magpie/internal/caps"
	"github.com/yetone/magpie/internal/gateway"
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
	h := Home{Version: version, Gateway: gateway.URL(), Console: console, Revision: rev, Banner: banner, RulesRevision: rulesRev, RulesSource: rulesSrc}
	codex, codexErr := agent.Find("codex")
	app := codexErr == nil && (agent.CodexAppInstalled() || codex.HasApp())
	cli := codexErr == nil && codex.BinPath() != ""
	for _, s := range Specs() {
		if s.ID == "codex-app" && !app && cli {
			continue
		}
		if s.ID == "codex" && !cli && app {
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
		ID: s.ID, Agent: AgentID(s), Name: s.Name, Icon: s.Icon, Kind: s.Kind,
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
		// The CLI lives under ~/.grok/bin before it has written a config,
		// and a config left behind after uninstall is not the program.
		c.Installed = grokProgram() || a.Detected()
		c.Version = a.InstalledVersion()
	case s.ID == "zcode":
		c.Installed = zcodeProgram() || a.HasApp() || a.Detected()
		c.Version = a.AppVersion()
	case s.ID == "codex-app":
		c.Installed = agent.CodexAppInstalled() || a.HasApp()
		c.Version = a.AppVersion()
	case s.ID == "workbuddy":
		// WorkBuddy.app is not in desktopApps, so HasApp does not see it.
		// Detected reads the bundle on a Mac (com.tencent.workbuddy.mac,
		// in /Applications or ~/Applications) and the data folder elsewhere.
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
	default:
		c.Installed = !a.CLIMissing() && (a.BinPath() != "" || a.InstalledVersion() != "")
		c.Version = a.InstalledVersion()
	}
	if !c.Installed {
		c.Version = ""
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

// zcodeProgram is Zhipu's ZCode app. The per-user installer on Windows
// puts ZCode.exe under %LOCALAPPDATA%\Programs\ZCode. On a Mac the app
// is ZCode.app in /Applications or in the user's own Applications.
func zcodeProgram() bool {
	for _, p := range zcodePlaces() {
		if fileExists(p) {
			return true
		}
	}
	return false
}

// zcodePlaces are the programs that count as ZCode installed.
func zcodePlaces() []string {
	var out []string
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		out = append(out, filepath.Join(local, "Programs", "ZCode", "ZCode.exe"))
	}
	out = append(out, "/Applications/ZCode.app/Contents/MacOS/ZCode")
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		out = append(out, filepath.Join(home, "Applications", "ZCode.app", "Contents", "MacOS", "ZCode"))
	}
	return out
}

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
