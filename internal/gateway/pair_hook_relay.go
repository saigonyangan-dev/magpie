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
	rulesPersistent = func(p provider.Provider, model string) bool {
		if p.ID != "x6-relay" && p.Preset != "x6-relay" {
			return false
		}
		return caps.Resolve(model, caps.Input{}).Persistent != ""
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
	clampRelayOutput = func(p provider.Provider, to provider.Protocol, model string, body []byte) []byte {
		if p.ID != "x6-relay" && p.Preset != "x6-relay" {
			return body
		}
		n := outputLimit(p, model)
		if n <= 0 {
			if f := caps.Resolve(model, caps.Input{}); f.MaxOutput > 0 {
				n = f.MaxOutput
			}
		}
		if n <= 0 {
			return body
		}
		return withMaxOutput(to, body, n)
	}
}
