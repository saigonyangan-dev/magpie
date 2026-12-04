//go:build relayonly

package catalog

import "github.com/yetone/magpie/internal/caps"

// applyCaps fills a relay model from the capability table. A recorded
// probe wins, then Zhipu's (and the other) published guides, then the
// list the relay returned, then Magpie's models.dev figures and the
// derived ZCode rules.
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
		m.Efforts = f.Efforts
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
	if f.Vision {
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
