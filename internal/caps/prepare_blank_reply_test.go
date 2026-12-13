package caps

import (
	"strings"
	"testing"

	"github.com/tidwall/gjson"
)

// Chatwoot #814: an assistant turn whose text is only whitespace (or an
// empty text part) beside its tool calls had its blocks dropped and was
// then sent with content:null, which Responses refuses with 400
// ("input[49].content"). No protocol may get a null content from Prepare.

func noNullContent(t *testing.T, out []byte, list string) {
	t.Helper()
	gjson.GetBytes(out, list).ForEach(func(k, v gjson.Result) bool {
		if c := v.Get("content"); c.Exists() && c.Type == gjson.Null {
			t.Errorf("%s[%d] has content:null: %s", list, k.Int(), v.Raw)
		}
		return true
	})
}

func TestResponsesBlankAssistantIsDropped(t *testing.T) {
	in := []byte(`{"model":"m","input":[` +
		`{"type":"message","role":"user","content":[{"type":"input_text","text":"list"}]},` +
		`{"type":"message","role":"assistant","content":[{"type":"output_text","text":"\n\n"}]},` +
		`{"type":"function_call","call_id":"c1","name":"ls","arguments":"{}"},` +
		`{"type":"function_call_output","call_id":"c1","output":""},` +
		`{"type":"message","role":"assistant","content":[{"type":"output_text","text":" "},{"type":"output_text","text":"done"}]},` +
		`{"type":"message","role":"assistant","content":[]},` +
		`{"type":"message","role":"assistant","content":null},` +
		`{"type":"message","role":"user","content":[{"type":"input_text","text":"more"}]}]}`)
	out := Prepare("responses", in)
	noNullContent(t, out, "input")
	items := gjson.GetBytes(out, "input").Array()
	if len(items) != 5 {
		t.Fatalf("want 5 items (two users, the call, its output, the assistant with text), got %d: %s", len(items), out)
	}
	if items[1].Get("type").String() != "function_call" || items[2].Get("type").String() != "function_call_output" {
		t.Fatalf("tool exchange moved or lost: %s", out)
	}
	if items[2].Get("content").Exists() {
		t.Fatalf("tool output gained content: %s", items[2].Raw)
	}
	if got := items[3].Get("content.#").Int(); got != 1 || items[3].Get("content.0.text").String() != "done" {
		t.Fatalf("assistant with text lost it or kept the blank block: %s", items[3].Raw)
	}
}

func TestResponsesAllBlankKeepsAUserTurn(t *testing.T) {
	in := []byte(`{"model":"m","input":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"  "}]}]}`)
	out := Prepare("responses", in)
	noNullContent(t, out, "input")
	items := gjson.GetBytes(out, "input").Array()
	if len(items) != 1 || items[0].Get("role").String() != "user" || items[0].Get("content.0.text").String() != "." {
		t.Fatalf("an input left empty was not given a user turn: %s", out)
	}
}

func TestChatBlankAssistantWithToolCallsLosesContent(t *testing.T) {
	in := []byte(`{"model":"m","messages":[` +
		`{"role":"user","content":"list"},` +
		`{"role":"assistant","content":[{"type":"text","text":""}],"tool_calls":[{"id":"c1","type":"function","function":{"name":"ls","arguments":"{}"}}]},` +
		`{"role":"tool","tool_call_id":"c1","content":[{"type":"text","text":" "}]},` +
		`{"role":"assistant","content":[{"type":"text","text":"\n"}],"function_call":{"name":"ls","arguments":"{}"}},` +
		`{"role":"assistant","content":[{"type":"text","text":" "}]},` +
		`{"role":"user","content":"more"}]}`)
	out := Prepare("chat", in)
	noNullContent(t, out, "messages")
	msgs := gjson.GetBytes(out, "messages").Array()
	if len(msgs) != 5 {
		t.Fatalf("want 5 messages (the blank assistant without a call dropped), got %d: %s", len(msgs), out)
	}
	if msgs[1].Get("content").Exists() || !msgs[1].Get("tool_calls").Exists() {
		t.Fatalf("assistant with tool calls should keep them and lose content: %s", msgs[1].Raw)
	}
	if c := msgs[2].Get("content"); c.Type != gjson.String || c.String() != "" {
		t.Fatalf("a blank tool result should be an empty string: %s", msgs[2].Raw)
	}
	if msgs[3].Get("content").Exists() || !msgs[3].Get("function_call").Exists() {
		t.Fatalf("assistant with a function call should keep it and lose content: %s", msgs[3].Raw)
	}
	if msgs[4].Get("role").String() != "user" {
		t.Fatalf("blank assistant without a call was kept: %s", out)
	}
}

func TestChatWhitespaceStringAssistantIsLeft(t *testing.T) {
	// A whitespace string beside tool calls is valid Chat; Prepare has no
	// reason to touch it.
	in := []byte(`{"model":"m","messages":[{"role":"user","content":"go"},{"role":"assistant","content":"\n\n","tool_calls":[{"id":"c1","type":"function","function":{"name":"ls","arguments":"{}"}}]},{"role":"tool","tool_call_id":"c1","content":"x"}]}`)
	if out := Prepare("chat", in); string(out) != string(in) {
		t.Fatalf("valid chat history rewritten: %s", out)
	}
}

func TestAnthropicBlankTextBlocksNeverLeaveEmptyContent(t *testing.T) {
	in := []byte(`{"model":"m","messages":[` +
		`{"role":"user","content":[{"type":"text","text":"list"}]},` +
		`{"role":"assistant","content":[{"type":"text","text":"\n\n"},{"type":"tool_use","id":"t1","name":"ls","input":{}}]},` +
		`{"role":"user","content":[{"type":"tool_result","tool_use_id":"t1","content":"a"}]},` +
		`{"role":"assistant","content":[{"type":"text","text":"  "}]},` +
		`{"role":"user","content":[{"type":"text","text":"more"}]}]}`)
	out := Prepare("anthropic", in)
	noNullContent(t, out, "messages")
	msgs := gjson.GetBytes(out, "messages").Array()
	if len(msgs) != 4 {
		t.Fatalf("want 4 messages (the all-blank assistant dropped), got %d: %s", len(msgs), out)
	}
	for i, m := range msgs {
		c := m.Get("content")
		if !c.Exists() || (c.IsArray() && len(c.Array()) == 0) {
			t.Fatalf("messages[%d] has no content: %s", i, m.Raw)
		}
		c.ForEach(func(_, b gjson.Result) bool {
			if b.Get("type").String() == "text" && strings.TrimSpace(b.Get("text").String()) == "" {
				t.Errorf("messages[%d] kept a blank text block: %s", i, m.Raw)
			}
			return true
		})
	}
	if got := msgs[1].Get("content.#").Int(); got != 1 || msgs[1].Get("content.0.type").String() != "tool_use" {
		t.Fatalf("assistant tool_use turn should keep only its tool_use: %s", msgs[1].Raw)
	}
}
