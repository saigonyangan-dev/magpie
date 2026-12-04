//go:build relayonly

package gateway

import (
	"context"

	"github.com/yetone/magpie/internal/caps"
	"github.com/yetone/magpie/internal/provider"
	"github.com/yetone/magpie/internal/settings"
)

func init() {
	adaptPair = caps.Adapt
	prepareRelay = func(p provider.Provider, proto provider.Protocol, body []byte) []byte {
		if p.ID != "x6-relay" && p.Preset != "x6-relay" {
			return body
		}
		return caps.Prepare(string(proto), body)
	}
	upstreamOrder = func(model string) []provider.Protocol {
		var out []provider.Protocol
		for _, name := range caps.Upstream(model) {
			switch name {
			case "chat":
				out = append(out, provider.Chat)
			case "responses":
				out = append(out, provider.Responses)
			case "anthropic", "messages":
				out = append(out, provider.Anthropic)
			case "gemini":
				out = append(out, provider.Gemini)
			}
		}
		return out
	}
	skipPair = func(agent, model string) string {
		plan := caps.PlanFor(agent, model, caps.Resolve(model, caps.Input{}))
		if !plan.Skip {
			return ""
		}
		if plan.Note != "" {
			return plan.Note
		}
		return "this pair is skipped"
	}
	keepRules = func(ctx context.Context) {
		caps.Start(ctx, settings.Dir())
	}
}
