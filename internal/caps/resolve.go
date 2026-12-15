// Package caps resolves what a model can do, and what one agent needs
// that model to look like.
//
// The model table is derived from ZCode's Apache-2.0 rule data and from
// the vendors' published guides. See third_party/zcode/NOTICE.
// A live probe wins, then an anchored ZCode rule, then a vendor guide,
// then the relay's /v1/models fields, then Magpie's models.dev figures.
// A signed rules document can replace the bundled table while the
// launcher is running. See remote.go.
package caps

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"sync"

	_ "embed"
)

//go:embed rules.json
var bundled []byte

// Fact is what we will tell an agent and the gateway about one model.
type Fact struct {
	Efforts       []string   `json:"efforts,omitempty"`
	DefaultEffort string     `json:"defaultEffort,omitempty"`
	Thinking      string     `json:"thinking,omitempty"` // forced, auto, or ""
	Context       int        `json:"context,omitempty"`
	MaxOutput     int        `json:"maxOutput,omitempty"`
	Vision        bool       `json:"vision,omitempty"`
	VisionSet     bool       `json:"visionSet,omitempty"`
	Tools         bool       `json:"tools,omitempty"`
	ToolsSet      bool       `json:"toolsSet,omitempty"`
	EffortField   string     `json:"effortField,omitempty"`
	OutputField   string     `json:"outputField,omitempty"`
	Upstream      []string   `json:"upstream_protocol,omitempty"`
	Sources       []string   `json:"sources,omitempty"`
	Conflicts     []Conflict `json:"conflicts,omitempty"`
	// Persistent is the word the Responses API is sent for Codex's
	// Persistent level (持续) on this model, "disabled" for GPT-6.3
	// Astra; "" when the model has no such level. See persistent.go.
	Persistent string `json:"persistent,omitempty"`
}

// Conflict is one field where two sources disagree.
type Conflict struct {
	Field   string `json:"field"`
	Source  string `json:"source"`
	Other   string `json:"other"`
	Kept    string `json:"kept"`
	Dropped string `json:"dropped"`
}

// Input is what the other sources said before the table is applied.
type Input struct {
	X6Efforts     []string
	X6Known       bool
	MagpieEfforts []string
	MagpieContext int
	MagpieOutput  int
	Probe         *Fact
}

type rule struct {
	Match         string   `json:"match"`
	Layer         string   `json:"layer"`
	Sources       []string `json:"sources"`
	Efforts       []string `json:"efforts"`
	DefaultEffort string   `json:"defaultEffort"`
	Thinking      string   `json:"thinking"`
	Context       int      `json:"context"`
	MaxOutput     int      `json:"maxOutput"`
	Vision        *bool    `json:"vision"`
	Tools         *bool    `json:"tools"`
	EffortField   string   `json:"effortField"`
	OutputField   string   `json:"outputField"`
	// Upstream is the protocols the relay is asked on, first choice
	// first. A later matching rule replaces an earlier list. A live
	// probe replaces the rules.
	Upstream []string `json:"upstream_protocol,omitempty"`
	// PersistentEffort names the Responses API's word for Codex's
	// Persistent level on the model ("disabled"), or "off" for none.
	// Optional: a launcher before v0.1.29 reads no such field and
	// ignores it. A later matching rule replaces an earlier one; with no
	// rule naming it, the built-in family rule decides (persistent.go).
	PersistentEffort string `json:"persistentEffort,omitempty"`
	re               *regexp.Regexp
}

var loadOnce sync.Once
var loaded []rule

func rules() []rule {
	if live := liveRules(); len(live) > 0 {
		return live
	}
	return builtinRules()
}

func builtinRules() []rule {
	loadOnce.Do(func() {
		loaded = compileRules(bundled)
	})
	return loaded
}

func compileRules(raw []byte) []rule {
	var doc struct {
		Rules []rule `json:"rules"`
	}
	if json.Unmarshal(raw, &doc) != nil {
		return nil
	}
	return compileRuleSlice(doc.Rules)
}

func compileRuleSlice(rules []rule) []rule {
	var out []rule
	for i := range rules {
		re, err := regexp.Compile("(?i)" + rules[i].Match)
		if err != nil {
			continue
		}
		// A pattern that still matches every family is the old ".*"
		// default, not a model rule. Anchoring did not make it specific.
		if re.MatchString("gemini-4-argon") && re.MatchString("gpt-6-sol") && re.MatchString("glm-5.4") {
			continue
		}
		rules[i].re = re
		out = append(out, rules[i])
	}
	return out
}

// Normalize strips a provider prefix and a relay suffix so a rule
// written for the vendor's id also matches the relay's id. The relay
// appends -discount, and -default on some Gemini ids.
func Normalize(id string) string {
	id = strings.ToLower(strings.TrimSpace(id))
	if i := strings.LastIndex(id, "/"); i >= 0 {
		id = id[i+1:]
	}
	for {
		next := strings.TrimSuffix(strings.TrimSuffix(id, "-discount"), "-default")
		if next == id {
			return id
		}
		id = next
	}
}

// Resolve merges the sources. Later layers replace earlier ones:
// Magpie's models.dev figures, then the relay's /v1/models fields, then
// a vendor's published guide, then an anchored ZCode rule, then a live
// probe. A ZCode pattern that only matched by a leading or trailing .*
// was anchored, so it cannot override a more specific id such as glm-5.4.
func Resolve(id string, in Input) Fact {
	name := Normalize(id)
	var z Fact
	var zSrc string
	for _, r := range rules() {
		if r.Layer == "docs" || r.re == nil || !r.re.MatchString(name) {
			continue
		}
		if len(r.Efforts) > 0 {
			z.Efforts = append([]string(nil), r.Efforts...)
			zSrc = "zcode"
		}
		if r.Context > 0 {
			z.Context = r.Context
		}
		if r.MaxOutput > 0 {
			z.MaxOutput = r.MaxOutput
		}
		if r.Vision != nil {
			z.Vision = *r.Vision
			z.VisionSet = true
		}
		if r.Tools != nil {
			z.Tools = *r.Tools
			z.ToolsSet = true
		}
	}
	var doc Fact
	var hasDoc bool
	for _, r := range rules() {
		if r.Layer != "docs" || r.re == nil || !r.re.MatchString(name) {
			continue
		}
		hasDoc = true
		doc = Fact{
			Efforts: append([]string(nil), r.Efforts...), DefaultEffort: r.DefaultEffort,
			Thinking: r.Thinking, Context: r.Context, MaxOutput: r.MaxOutput,
			EffortField: r.EffortField, OutputField: r.OutputField,
			Sources: append([]string(nil), r.Sources...),
		}
		if r.Vision != nil {
			doc.Vision = *r.Vision
			doc.VisionSet = true
		}
		if r.Tools != nil {
			doc.Tools = *r.Tools
			doc.ToolsSet = true
		}
	}
	out := Fact{Sources: []string{}}
	take := func(src string, efforts []string, def, thinking string, ctx, outN int, vision, tools bool, visSet, toolSet bool, field, ofield string) {
		if len(efforts) > 0 {
			if len(out.Efforts) > 0 && !same(out.Efforts, efforts) {
				out.Conflicts = append(out.Conflicts, Conflict{Field: "efforts", Source: src, Other: strings.Join(out.Sources, ","), Kept: strings.Join(efforts, ","), Dropped: strings.Join(out.Efforts, ",")})
			}
			out.Efforts = append([]string(nil), efforts...)
		}
		if def != "" {
			out.DefaultEffort = def
		}
		if thinking != "" {
			out.Thinking = thinking
		}
		if ctx > 0 {
			out.Context = ctx
		}
		if outN > 0 {
			out.MaxOutput = outN
		}
		if visSet {
			out.Vision = vision
			out.VisionSet = true
		}
		if toolSet {
			out.Tools = tools
			out.ToolsSet = true
		}
		if field != "" {
			out.EffortField = field
		}
		if ofield != "" {
			out.OutputField = ofield
		}
		if src != "" {
			out.Sources = append(out.Sources, src)
		}
	}
	if len(in.MagpieEfforts) > 0 || in.MagpieContext > 0 || in.MagpieOutput > 0 {
		take("magpie", in.MagpieEfforts, "", "", in.MagpieContext, in.MagpieOutput, false, false, false, false, "", "")
	}
	if in.X6Known || len(in.X6Efforts) > 0 {
		take("x6", in.X6Efforts, "", "", 0, 0, false, false, false, false, "", "")
	}
	if hasDoc {
		take("docs", doc.Efforts, doc.DefaultEffort, doc.Thinking, doc.Context, doc.MaxOutput, doc.Vision, doc.Tools, doc.VisionSet, doc.ToolsSet, doc.EffortField, doc.OutputField)
	}
	// A probe rule may name vision or tools and no efforts. That answer
	// still applies: hy4's image calls are refused upstream, and the
	// rule is what tells agents the model is text-only.
	if len(z.Efforts) > 0 || z.Context > 0 || z.VisionSet || z.ToolsSet {
		take(zSrc, z.Efforts, "", "", z.Context, z.MaxOutput, z.Vision, z.Tools, z.VisionSet, z.ToolsSet, "", "")
	}
	if in.Probe != nil {
		p := in.Probe
		take("probe", p.Efforts, p.DefaultEffort, p.Thinking, p.Context, p.MaxOutput, p.Vision, p.Tools, p.VisionSet, p.ToolsSet, p.EffortField, p.OutputField)
	}
	out.Efforts = stripPersistent(out.Efforts)
	out.Upstream = upstreamOf(name)
	out.Persistent = persistentOf(name, out.Efforts)
	if in.Probe != nil && len(in.Probe.Upstream) > 0 {
		out.Upstream = append([]string(nil), in.Probe.Upstream...)
	}
	if out.DefaultEffort == "" && len(out.Efforts) > 0 {
		out.DefaultEffort = fallbackEffort(out.Efforts)
	}
	if out.EffortField == "" && len(out.Efforts) > 0 {
		out.EffortField = "reasoning_effort"
	}
	return out
}

// upstreamOf is the last matching rule's protocol list. The relay is
// asked on the first one it still serves.
func upstreamOf(name string) []string {
	var up []string
	for _, r := range rules() {
		if r.re == nil || !r.re.MatchString(name) || len(r.Upstream) == 0 {
			continue
		}
		up = append([]string(nil), r.Upstream...)
	}
	return up
}

// Upstream is the protocol list in force for id: a live probe when one
// is loaded, otherwise the signed rules.
func Upstream(id string) []string {
	return Resolve(id, Input{Probe: LoadProbe(id)}).Upstream
}

func same(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// ProbeFile is where a finished probe is cached. Tests replace it.
var ProbeFile = func() string { return "" }

// LoadProbe reads a cached probe for id. A missing file is no probe.
func LoadProbe(id string) *Fact {
	path := ProbeFile()
	if path == "" {
		return nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var all map[string]Fact
	if json.Unmarshal(b, &all) != nil {
		return nil
	}
	f, ok := all[Normalize(id)]
	if !ok {
		return nil
	}
	return &f
}

// fallbackEffort is the default for a model whose sources name none: high
// where the model has it, else its top level. Persistent is never in
// efforts (Fact.Levels adds it after), so it is never the default. x6's
// /v1/models lists reasoning_efforts with no default, and the top one (max) written as
// Kimi Code's, Droid's and WorkBuddy's default_effort ran every turn of
// GPT and Claude at their slowest, dearest level (deep test 2026-12-13).
func fallbackEffort(efforts []string) string {
	for _, e := range efforts {
		if strings.EqualFold(e, "high") {
			return e
		}
	}
	return efforts[len(efforts)-1]
}
