package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"

	"github.com/yetone/magpie/internal/provider"
)

// pairAgentKey is the agent a request came from, read when the upstream
// body is rewritten. The relay build fills it. Other builds leave the
// body as it was.
type pairAgentKey struct{}

func withPairAgent(ctx context.Context, agent string) context.Context {
	if ctx == nil || agent == "" {
		return ctx
	}
	return context.WithValue(ctx, pairAgentKey{}, agent)
}

func pairAgent(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	s, _ := ctx.Value(pairAgentKey{}).(string)
	return s
}

// adaptPair rewrites the upstream body for the agent and model. The
// relay build points it at the signed rules. It is otherwise the body
// unchanged, so a stock build does not apply the relay table.
var adaptPair = func(agent, model, proto string, body []byte) []byte { return body }

// prepareRelay normalizes a relay provider's upstream body (a blank
// turn, a request for usage). Other providers, and a stock build, are
// left as they were.
var prepareRelay = func(p provider.Provider, proto provider.Protocol, body []byte) []byte { return body }

// skipPair is the note on a pair the signed rules say not to send.
// Empty means the request goes out. The relay build fills it.
var skipPair = func(agent, model string) string { return "" }

// upstreamOrder is the protocols a model is asked on, first choice
// first. Empty leaves the provider's own order. The relay build fills
// it from the signed rules.
var upstreamOrder = func(model string) []provider.Protocol { return nil }

// rulesPersistent reports whether the signed rules give model Codex's
// Persistent at p, whatever p's cached model list says: a list fetched
// before the rules named it has no "persistent" among its levels. The
// relay build fills it (caps.Fact.Persistent).
var rulesPersistent = func(p provider.Provider, model string) bool { return false }

// skippedPair is the answer for that pair, so nothing is sent upstream.
func skippedPair(why string) *http.Response {
	b, _ := json.Marshal(map[string]any{"error": map[string]any{"message": why, "type": "rules"}})
	return &http.Response{
		StatusCode:    http.StatusNotFound,
		Status:        "404 Not Found",
		Header:        http.Header{"Content-Type": []string{"application/json"}},
		Body:          io.NopCloser(bytes.NewReader(b)),
		ContentLength: int64(len(b)),
	}
}

// keepRules fetches the signed rules on a relay build. It does nothing
// on a stock build.
var keepRules = func(context.Context) {}

// clampRelayOutput lowers a relay request that asks for more output than
// the model's listed maximum. A stock build leaves the body as it came.
var clampRelayOutput = func(p provider.Provider, to provider.Protocol, model string, body []byte) []byte {
	return body
}
