//go:build relayonly

package catalog

import "github.com/yetone/magpie/internal/caps"

// applyCaps fills a relay model from the capability table. A recorded
// probe wins, then an anchored ZCode rule, then a vendor's published
// guide, then the list the relay returned, then Magpie's models.dev
// figures.
func applyCaps(m *Model) {
	if m == nil {
		return
	}
	f := caps.Resolve(m.ID, caps.Input{
		X6Efforts:     m.Efforts,
		X6Known:       m.EffortsKnown,
		MagpieEfforts: EffortsOf(m.ID),
		MagpieContext: ContextOf(m.ID),
		MagpieOutput:  OutputOf(m.ID),
		Probe:         caps.LoadProbe(m.ID),
	})
	if len(f.Efforts) > 0 {
		// with Codex's Persistent after them where the model has it
		// (caps.Fact.Levels); the default stays one of the model's own
		m.Efforts = f.Levels()
		m.EffortsKnown = true
		m.Reasoning = true
	}
	if f.DefaultEffort != "" {
		m.DefaultEffort = f.DefaultEffort
	}
	if f.Thinking == "forced" {
		m.AlwaysThinks = true
	}
	if m.Context == 0 && f.Context > 0 {
		m.Context = f.Context
	}
	if m.Output == 0 && f.MaxOutput > 0 {
		m.Output = f.MaxOutput
	}
	// A rule that says the model does not see, or an override that strips
	// pictures, wins over a list that advertised image input. Agents read
	// this flag and then do not send an image.
	if f.VisionSet && !f.Vision || caps.StripsImages(m.ID) {
		no := false
		m.ImageInput = &no
		m.Images = false
		m.InputModalities = textOnlyModalities(m.InputModalities)
	} else if f.Vision {
		yes := true
		m.ImageInput = &yes
		m.Images = true
	}
	for _, c := range f.Conflicts {
		// A disagreement is logged when a request is resolved, not on
		// every catalog read: the probe file is the record.
		_ = c
	}
}

func textOnlyModalities(in []string) []string {
	var out []string
	for _, s := range in {
		if s != "image" {
			out = append(out, s)
		}
	}
	if len(out) == 0 {
		return []string{"text"}
	}
	return out
}
