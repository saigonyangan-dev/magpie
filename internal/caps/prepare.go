package caps

import (
	"bytes"
	"encoding/json"
	"strings"
)

// blankTurn is the smallest user text a relay accepts in place of an
// empty or whitespace-only turn. Several upstreams answer that shape
// with 400 ("messages is required", "input or previous_response_id")
// after they trim, and a translated Messages body drops the blank
// block and then has no messages left.
const blankTurn = "."

// ImageNote is the text put where an image was, on a model that does
// not accept one. The picture is not sent on.
const ImageNote = "[Image omitted: this model accepts text only.]"

// Prepare normalizes a relay upstream body: a blank user turn becomes
// a dot, and a streaming Chat request asks for a usage frame. A body
// that needs neither is returned as it arrived.
func Prepare(proto string, body []byte) []byte {
	if !json.Valid(body) {
		return body
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var m map[string]any
	if dec.Decode(&m) != nil {
		return body
	}
	changed := false
	switch proto {
	case "responses":
		changed = normalizeResponses(m)
	case "gemini":
		changed = normalizeGemini(m)
	default:
		changed = normalizeMessages(m, proto == "anthropic")
	}
	if proto == "chat" || proto == "" {
		if askUsage(m) {
			changed = true
		}
	}
	if !changed {
		return body
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if enc.Encode(m) != nil {
		return body
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n"))
}

// askUsage sets stream_options.include_usage on a streaming Chat body
// that did not name it. Models that omit usage unless asked (Grok,
// Qwen, MiMo) then send a usage frame. One that refuses the field is
// asked again without it by the gateway's optional-field retry.
func askUsage(m map[string]any) bool {
	stream, _ := m["stream"].(bool)
	if !stream {
		return false
	}
	so, _ := m["stream_options"].(map[string]any)
	if so == nil {
		so = map[string]any{}
	}
	if v, ok := so["include_usage"].(bool); ok && v {
		return false
	}
	so["include_usage"] = true
	m["stream_options"] = so
	return true
}

func normalizeMessages(m map[string]any, blocks bool) bool {
	raw, ok := m["messages"].([]any)
	if !ok {
		m["messages"] = []any{userTurn(blankTurn, blocks)}
		return true
	}
	changed := false
	var kept []any
	for _, item := range raw {
		msg, _ := item.(map[string]any)
		if msg == nil {
			kept = append(kept, item)
			continue
		}
		if fillBlank(msg, blocks) {
			changed = true
		}
		if droppableTurn(msg) {
			changed = true
			continue
		}
		kept = append(kept, msg)
	}
	if !hasUser(kept) {
		kept = append(kept, userTurn(blankTurn, blocks))
		changed = true
	}
	if changed {
		m["messages"] = kept
	}
	return changed
}

func normalizeResponses(m map[string]any) bool {
	raw, ok := m["input"]
	if !ok || raw == nil {
		m["input"] = []any{responsesUser(blankTurn)}
		return true
	}
	switch v := raw.(type) {
	case string:
		if strings.TrimSpace(v) != "" {
			return false
		}
		m["input"] = blankTurn
		return true
	case []any:
		changed := false
		var next []any
		for _, item := range v {
			msg, _ := item.(map[string]any)
			if msg == nil {
				next = append(next, item)
				continue
			}
			if str(msg["type"]) == "input_text" && strings.TrimSpace(str(msg["text"])) == "" {
				msg["text"] = blankTurn
				changed = true
			}
			if fillBlank(msg, false) {
				changed = true
			}
			if emptyReply(msg) {
				// A Responses message item must carry content; an
				// assistant (or system) item left with none is dropped
				// rather than sent as content:null (Chatwoot #814).
				changed = true
				continue
			}
			next = append(next, msg)
		}
		if len(next) == 0 {
			next = []any{responsesUser(blankTurn)}
			changed = true
		}
		if changed {
			m["input"] = next
		}
		return changed
	default:
		return false
	}
}

func normalizeGemini(m map[string]any) bool {
	raw, ok := m["contents"].([]any)
	if !ok {
		m["contents"] = []any{map[string]any{"role": "user", "parts": []any{map[string]any{"text": blankTurn}}}}
		return true
	}
	changed := false
	var kept []any
	for _, item := range raw {
		c, _ := item.(map[string]any)
		if c == nil {
			kept = append(kept, item)
			continue
		}
		parts, _ := c["parts"].([]any)
		var next []any
		for _, p := range parts {
			part, _ := p.(map[string]any)
			if part == nil {
				next = append(next, p)
				continue
			}
			if text, isText := part["text"].(string); isText && part["inlineData"] == nil && strings.TrimSpace(text) == "" {
				changed = true
				continue
			}
			next = append(next, p)
		}
		if len(next) == 0 {
			changed = true
			continue
		}
		if len(next) != len(parts) {
			c["parts"] = next
			changed = true
		}
		kept = append(kept, c)
	}
	if len(kept) == 0 {
		kept = []any{map[string]any{"role": "user", "parts": []any{map[string]any{"text": blankTurn}}}}
		changed = true
	}
	if changed {
		m["contents"] = kept
	}
	return changed
}

// fillBlank turns a whitespace-only user text into a dot, and drops
// empty text blocks. An assistant turn and a tool result are left,
// including an empty one a tool call needs beside it. A turn other than
// the user's whose blocks were all blank never gets content:null: a tool
// result keeps an empty string, and any other turn loses the field, so a
// Chat assistant with tool calls goes on without it and the caller drops
// one that has nothing left (droppableTurn, emptyReply).
func fillBlank(msg map[string]any, blocks bool) bool {
	// A Responses item that is not a message (a function call, its
	// output, reasoning) has no content field. Putting one on it is
	// an unknown parameter and the whole request is refused.
	if kind := str(msg["type"]); kind != "" && kind != "message" {
		return false
	}
	role := str(msg["role"])
	if role == "" {
		role = "user"
	}
	switch c := msg["content"].(type) {
	case string:
		if strings.TrimSpace(c) != "" || role != "user" {
			return false
		}
		if blocks {
			msg["content"] = []any{map[string]any{"type": "text", "text": blankTurn}}
		} else {
			msg["content"] = blankTurn
		}
		return true
	case []any:
		var keep []any
		dropped := false
		for _, p := range c {
			part, _ := p.(map[string]any)
			if part == nil {
				keep = append(keep, p)
				continue
			}
			t := str(part["type"])
			if t == "text" || t == "input_text" || t == "output_text" || (t == "" && part["text"] != nil) {
				if text, _ := part["text"].(string); strings.TrimSpace(text) == "" {
					dropped = true
					continue
				}
			}
			keep = append(keep, p)
		}
		if !dropped {
			return false
		}
		if len(keep) == 0 && role == "user" {
			if blocks || str(msg["type"]) == "message" {
				kind := "text"
				if str(msg["type"]) == "message" {
					kind = "input_text"
				}
				msg["content"] = []any{map[string]any{"type": kind, "text": blankTurn}}
			} else {
				msg["content"] = blankTurn
			}
			return true
		}
		if len(keep) == 0 {
			if role == "tool" {
				msg["content"] = ""
			} else {
				delete(msg, "content")
			}
			return true
		}
		msg["content"] = keep
		return true
	default:
		if role == "user" && msg["content"] == nil && msg["tool_calls"] == nil {
			msg["content"] = blankTurn
			return true
		}
		return false
	}
}

func droppableTurn(msg map[string]any) bool {
	if msg["tool_calls"] != nil || msg["function_call"] != nil || str(msg["tool_call_id"]) != "" || str(msg["role"]) == "tool" {
		return false
	}
	switch c := msg["content"].(type) {
	case nil:
		return true
	case string:
		return strings.TrimSpace(c) == ""
	case []any:
		return len(c) == 0
	default:
		return false
	}
}

// emptyReply reports a Responses message item, other than the user's,
// that has no content left: missing, null, an empty list or a blank
// string. Items that are not messages (function calls, their output,
// reasoning) never carry content and are not counted.
func emptyReply(msg map[string]any) bool {
	if kind := str(msg["type"]); kind != "" && kind != "message" {
		return false
	}
	role := str(msg["role"])
	if role == "" || role == "user" {
		return false
	}
	switch c := msg["content"].(type) {
	case nil:
		return true
	case string:
		return strings.TrimSpace(c) == ""
	case []any:
		return len(c) == 0
	default:
		return false
	}
}

func hasUser(msgs []any) bool {
	for _, item := range msgs {
		msg, _ := item.(map[string]any)
		if msg == nil {
			continue
		}
		role := str(msg["role"])
		if role == "user" || role == "" {
			return true
		}
	}
	return false
}

func userTurn(text string, blocks bool) map[string]any {
	if blocks {
		return map[string]any{"role": "user", "content": []any{map[string]any{"type": "text", "text": text}}}
	}
	return map[string]any{"role": "user", "content": text}
}

func responsesUser(text string) map[string]any {
	return map[string]any{"type": "message", "role": "user", "content": []any{map[string]any{"type": "input_text", "text": text}}}
}
