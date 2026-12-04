package gateway

import "context"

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

// keepRules fetches the signed rules on a relay build. It does nothing
// on a stock build.
var keepRules = func(context.Context) {}
