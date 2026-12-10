package gateway

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"

	"github.com/tidwall/gjson"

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

// listedEfforts is the vendor list's reasoning levels for p's model, and
// whether the list named them (including naming none).
func listedEfforts(p provider.Provider, model string) (levels []string, known bool) {
	for _, e := range provider.Served() {
		if e.Provider != nil && e.Provider.ID == p.ID && (e.Model == model || e.ID == model) {
			return e.Efforts, e.EffortsKnown
		}
	}
	return nil, false
}

// applyListedEffort copies an effort the client asked (output_config.effort,
// or reasoning_effort already) onto reasoning_effort when the model's list
// names that field, fitted to the levels the list gave (reasoning_efforts).
// A list that named no levels leaves the asked level. A list that named
// none drops the field. A model whose list doesn't name reasoning_effort
// is left as it was. An Anthropic body says its effort in fields of its
// own (output_config.effort, a thinking budget), and a relay's Anthropic
// endpoint turns the extra field away (X6's Claude models: "reasoning_effort:
// Extra inputs are not permitted"), so it is left as it was.
func applyListedEffort(to provider.Protocol, body []byte, params, levels []string, known bool) []byte {
	if to == provider.Anthropic || !slices.Contains(params, "reasoning_effort") || !json.Valid(body) {
		return body
	}
	level := strings.ToLower(strings.TrimSpace(gjson.GetBytes(body, "output_config.effort").String()))
	if level == "" {
		level = strings.ToLower(strings.TrimSpace(gjson.GetBytes(body, "reasoning_effort").String()))
	}
	if level == "none" || level == "off" {
		level = ""
	}
	if known {
		if len(levels) == 0 || level == "" {
			return withoutFields(body, "reasoning_effort")
		}
		level = fitEffort(level, levels)
		if level == "" {
			return withoutFields(body, "reasoning_effort")
		}
	} else if level == "" {
		return body
	}
	return withFields(body, map[string]any{"reasoning_effort": level})
}
