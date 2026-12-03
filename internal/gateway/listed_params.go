package gateway

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/yetone/magpie/internal/provider"
)

// listedParams is the vendor list's supported_parameters for p's model,
// empty when the list did not say.
func listedParams(p provider.Provider, model string) []string {
	cat := provider.Served()
	for i := range cat {
		e := &cat[i]
		if e.Provider != nil && e.Provider.ID == p.ID && (e.Model == model || e.ID == model) && len(e.Params) > 0 {
			return e.Params
		}
	}
	return nil
}

// fitListedParams drops request fields the model's list does not name, and
// sends a reply cap as max_tokens when that is the field the list names.
// A Chat request's developer role is already rewritten to system. A
// Responses request keeps developer for an OpenAI model, which that API
// uses as a role, and rewrites it for every other vendor.
func fitListedParams(model string, body []byte, params []string) []byte {
	if len(params) == 0 || !json.Valid(body) {
		return body
	}
	has := map[string]bool{}
	for _, p := range params {
		has[p] = true
	}
	var drop []string
	for _, f := range []string{"temperature", "top_p", "top_k", "frequency_penalty", "presence_penalty", "seed", "response_format", "stop", "stop_sequences", "reasoning_effort"} {
		if !has[f] {
			drop = append(drop, f)
		}
	}
	if !has["reasoning"] && !has["reasoning_effort"] && !has["thinking"] {
		drop = append(drop, "reasoning")
	}
	if !has["thinking"] {
		drop = append(drop, "thinking", "enable_thinking")
	}
	body = withoutFields(body, drop...)
	if has["max_tokens"] && !has["max_completion_tokens"] {
		body = completionAsMaxTokens(body)
	}
	if !openaiModel(model) {
		body = developerRolesToSystem(body)
	}
	return body
}

func openaiModel(model string) bool {
	model = strings.ToLower(model)
	return strings.Contains(model, "openai/") || strings.HasPrefix(model, "gpt-") || strings.Contains(model, "/gpt-")
}

// completionAsMaxTokens renames max_completion_tokens to max_tokens.
func completionAsMaxTokens(body []byte) []byte {
	if !bodyHas(body, `"max_completion_tokens"`) {
		return body
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var m map[string]any
	if dec.Decode(&m) != nil {
		return body
	}
	n, ok := m["max_completion_tokens"]
	if !ok {
		return body
	}
	delete(m, "max_completion_tokens")
	if _, has := m["max_tokens"]; !has {
		m["max_tokens"] = n
	}
	out, err := json.Marshal(m)
	if err != nil {
		return body
	}
	return out
}

// developerRolesToSystem rewrites a developer role in messages and in a
// Responses input to system. Vendors other than OpenAI reject developer.
func developerRolesToSystem(body []byte) []byte {
	if !bodyHas(body, `"developer"`) {
		return body
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var m map[string]any
	if dec.Decode(&m) != nil {
		return body
	}
	changed := rewriteRole(m["messages"]) || rewriteRole(m["input"])
	if !changed {
		return body
	}
	out, err := json.Marshal(m)
	if err != nil {
		return body
	}
	return out
}

func rewriteRole(v any) bool {
	msgs, _ := v.([]any)
	changed := false
	for _, item := range msgs {
		msg, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if msg["role"] == "developer" {
			msg["role"] = "system"
			changed = true
		}
	}
	return changed
}
