package gateway

import (
	"bytes"
	"encoding/json"
	"net/http"
	"unicode/utf8"

	"github.com/yetone/magpie/internal/provider"
)

// relayFillsUsage reports whether a reply from this provider should
// gain an estimated usage object when the upstream named none. Agents
// that compact from the usage field (Claude Code, Codex) otherwise see
// a context window that never moves.
func relayFillsUsage(p provider.Provider) bool {
	return p.ID == "x6-relay" || p.Preset == "x6-relay"
}

// estimateTokens is a character estimate, four runes to a token, at
// least one when there is any text. It is what a reply uses when the
// upstream counted nothing.
func estimateTokens(b []byte) int {
	n := utf8.RuneCount(b)
	if n == 0 {
		return 1
	}
	t := n / 4
	if t < 1 {
		t = 1
	}
	return t
}

// usageFill writes a protocol's usage object onto a 2xx reply that
// did not carry one. A reply that already named usage is unchanged.
type usageFill struct {
	w     http.ResponseWriter
	proto provider.Protocol
	sse   bool
	inTok int

	seen        bool
	sawData     bool
	passthrough bool
	outByte     int
	pending     []byte
	done        bool
}

func (u *usageFill) Header() http.Header { return u.w.Header() }

func (u *usageFill) WriteHeader(code int) { u.w.WriteHeader(code) }

func (u *usageFill) Flush() {
	if f, ok := u.w.(http.Flusher); ok {
		f.Flush()
	}
}

func (u *usageFill) Write(p []byte) (int, error) {
	n := len(p)
	u.outByte += n
	if !u.sse {
		// A whole reply can arrive in several reads. Hold it and add
		// usage once, in finish, when the JSON is complete. Past 8MB
		// the reply is already on its way and is left as it came.
		if u.passthrough {
			_, err := u.w.Write(p)
			return n, err
		}
		if len(u.pending)+len(p) > 8<<20 {
			if len(u.pending) > 0 {
				_, _ = u.w.Write(u.pending)
				u.pending = nil
			}
			u.passthrough = true
			u.seen = true
			_, err := u.w.Write(p)
			return n, err
		}
		u.pending = append(u.pending, p...)
		if usageKey(u.pending) {
			u.seen = true
		}
		return n, nil
	}
	u.pending = append(u.pending, p...)
	for {
		i := bytes.IndexByte(u.pending, '\n')
		if i < 0 {
			break
		}
		line := append([]byte(nil), u.pending[:i+1]...)
		u.pending = u.pending[i+1:]
		if err := u.writeLine(line); err != nil {
			return n, err
		}
	}
	return n, nil
}

func (u *usageFill) writeLine(line []byte) error {
	if usageKey(line) {
		u.seen = true
	}
	trim := bytes.TrimSpace(line)
	if bytes.HasPrefix(trim, []byte("data:")) {
		payload := bytes.TrimSpace(bytes.TrimPrefix(trim, []byte("data:")))
		if len(payload) > 0 && !bytes.Equal(payload, []byte("[DONE]")) && !bytes.Contains(payload, []byte(`"error"`)) {
			u.sawData = true
		}
	}
	if !u.seen && u.proto == provider.Responses && bytes.Contains(line, []byte(`"response.completed"`)) {
		if patched := patchCompleted(line, u.inTok, u.outTokens()); patched != nil {
			u.seen = true
			_, err := u.w.Write(patched)
			return err
		}
	}
	if !u.seen && terminalLine(u.proto, line) {
		if err := u.emit(); err != nil {
			return err
		}
	}
	_, err := u.w.Write(line)
	return err
}

// finish adds usage when the reply ended without a terminal marker and
// without a usage field. It is idempotent.
func (u *usageFill) finish() {
	if u == nil || u.done {
		return
	}
	u.done = true
	if !u.sse {
		body := u.pending
		u.pending = nil
		if len(body) == 0 {
			return
		}
		if !u.seen && json.Valid(bytes.TrimSpace(body)) && !usageKey(body) {
			body = insertUsage(u.proto, body, u.inTok, estimateTokens(body))
		}
		_, _ = u.w.Write(body)
		return
	}
	if len(u.pending) > 0 {
		_, _ = u.w.Write(u.pending)
		u.pending = nil
	}
	if u.seen || !u.sawData {
		return
	}
	_ = u.emit()
	if f, ok := u.w.(http.Flusher); ok {
		f.Flush()
	}
}

func (u *usageFill) emit() error {
	if u.seen {
		return nil
	}
	u.seen = true
	_, err := u.w.Write(usageEvent(u.proto, u.sse, u.inTok, u.outTokens()))
	return err
}

func (u *usageFill) outTokens() int {
	// outByte counts JSON as well as text. Four bytes a token is the
	// same estimate as the request, and an over-count makes an agent
	// compact sooner rather than later.
	t := u.outByte / 4
	if t < 1 {
		t = 1
	}
	return t
}

// patchCompleted adds usage to a response.completed data line that
// named none. nil means the line was not that event.
func patchCompleted(line []byte, in, out int) []byte {
	trim := bytes.TrimSpace(line)
	payload := trim
	if bytes.HasPrefix(trim, []byte("data:")) {
		payload = bytes.TrimSpace(bytes.TrimPrefix(trim, []byte("data:")))
	}
	var m map[string]any
	if json.Unmarshal(payload, &m) != nil {
		return nil
	}
	if m["type"] != "response.completed" {
		return nil
	}
	resp, _ := m["response"].(map[string]any)
	if resp == nil {
		resp = map[string]any{}
	}
	if _, ok := resp["usage"]; ok {
		return nil
	}
	resp["usage"] = map[string]int{"input_tokens": in, "output_tokens": out}
	m["response"] = resp
	b, err := json.Marshal(m)
	if err != nil {
		return nil
	}
	nl := []byte("\n")
	if bytes.HasSuffix(line, []byte("\n")) {
		return append(append([]byte("data: "), b...), nl...)
	}
	return append([]byte("data: "), b...)
}

func usageKey(b []byte) bool {
	return bytes.Contains(b, []byte(`"usage":`)) ||
		bytes.Contains(b, []byte(`"input_tokens":`)) ||
		bytes.Contains(b, []byte(`"prompt_tokens":`)) ||
		bytes.Contains(b, []byte(`"usageMetadata"`))
}

func terminalLine(proto provider.Protocol, line []byte) bool {
	trim := bytes.TrimSpace(line)
	if bytes.Contains(trim, []byte("[DONE]")) {
		return true
	}
	switch proto {
	case provider.Anthropic:
		return bytes.Contains(trim, []byte(`"message_stop"`)) || bytes.Contains(trim, []byte("message_stop"))
	case provider.Responses:
		return bytes.Contains(trim, []byte(`"response.completed"`)) || bytes.Contains(trim, []byte(`"response.incomplete"`))
	default:
		return false
	}
}

func usageEvent(proto provider.Protocol, sse bool, in, out int) []byte {
	if !sse {
		return nil
	}
	var payload []byte
	switch proto {
	case provider.Anthropic:
		payload, _ = json.Marshal(map[string]any{
			"type":  "message_delta",
			"delta": map[string]any{},
			"usage": map[string]int{"input_tokens": in, "output_tokens": out},
		})
		return append(append([]byte("event: message_delta\ndata: "), payload...), "\n\n"...)
	case provider.Responses:
		payload, _ = json.Marshal(map[string]any{
			"type": "response.completed",
			"response": map[string]any{
				"id": "relay-usage", "status": "completed",
				"usage": map[string]int{"input_tokens": in, "output_tokens": out},
			},
		})
	case provider.Gemini:
		payload, _ = json.Marshal(map[string]any{
			"usageMetadata": map[string]int{
				"promptTokenCount": in, "candidatesTokenCount": out, "totalTokenCount": in + out,
			},
		})
	default:
		payload, _ = json.Marshal(map[string]any{
			"id": "relay-usage", "object": "chat.completion.chunk", "choices": []any{},
			"usage": map[string]int{"prompt_tokens": in, "completion_tokens": out, "total_tokens": in + out},
		})
	}
	return append(append([]byte("data: "), payload...), "\n\n"...)
}

func insertUsage(proto provider.Protocol, body []byte, in, out int) []byte {
	var m map[string]json.RawMessage
	if json.Unmarshal(body, &m) != nil {
		return body
	}
	switch proto {
	case provider.Anthropic:
		m["usage"], _ = json.Marshal(map[string]int{"input_tokens": in, "output_tokens": out})
	case provider.Gemini:
		m["usageMetadata"], _ = json.Marshal(map[string]int{
			"promptTokenCount": in, "candidatesTokenCount": out, "totalTokenCount": in + out,
		})
	case provider.Responses:
		if len(m["response"]) > 0 {
			var resp map[string]json.RawMessage
			if json.Unmarshal(m["response"], &resp) == nil {
				resp["usage"], _ = json.Marshal(map[string]int{"input_tokens": in, "output_tokens": out})
				m["response"], _ = json.Marshal(resp)
				break
			}
		}
		m["usage"], _ = json.Marshal(map[string]int{"input_tokens": in, "output_tokens": out})
	default:
		m["usage"], _ = json.Marshal(map[string]int{"prompt_tokens": in, "completion_tokens": out, "total_tokens": in + out})
	}
	b, err := json.Marshal(m)
	if err != nil {
		return body
	}
	return b
}
