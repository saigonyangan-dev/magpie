package gateway

import (
	"testing"

	"github.com/tidwall/gjson"
	"github.com/yetone/magpie/internal/caps"
)

// WorkBuddy-style multi-turn chat with tool calls, assistant turns whose
// content is whitespace or an empty text part beside tool_calls.
const c814Chat = `{"model":"openai/gpt-6.3-astra-discount","stream":true,"messages":[
{"role":"system","content":"You are WorkBuddy."},
{"role":"user","content":"列出目录"},
{"role":"assistant","content":"\n\n","tool_calls":[{"id":"call_1","type":"function","function":{"name":"ls","arguments":"{\"path\":\".\"}"}}]},
{"role":"tool","tool_call_id":"call_1","content":"a.txt\nb.txt"},
{"role":"assistant","content":[{"type":"text","text":""}],"tool_calls":[{"id":"call_2","type":"function","function":{"name":"cat","arguments":"{\"path\":\"a.txt\"}"}}]},
{"role":"tool","tool_call_id":"call_2","content":""},
{"role":"assistant","content":"","tool_calls":[{"id":"call_3","type":"function","function":{"name":"cat","arguments":"{}"}}]},
{"role":"tool","tool_call_id":"call_3","content":"x"},
{"role":"assistant","content":null,"tool_calls":[{"id":"call_4","type":"function","function":{"name":"cat","arguments":"{}"}}]},
{"role":"tool","tool_call_id":"call_4","content":"y"},
{"role":"assistant","content":" "},
{"role":"user","content":"继续"}],
"tools":[{"type":"function","function":{"name":"ls","parameters":{"type":"object"}}},{"type":"function","function":{"name":"cat","parameters":{"type":"object"}}}]}`

// Chatwoot #814: WorkBuddy's chat history translated for an x6 relay
// upstream must never carry content:null after caps.Prepare, on any of the
// three protocols. Before the fix the Responses body had three assistant
// items with content:null and x6 answered 400 ("input[49].content").
func TestChatToResponsesBlankAssistantNotNull(t *testing.T) {
	req, err := parseChat([]byte(c814Chat))
	if err != nil {
		t.Fatal(err)
	}
	type target struct {
		proto, list string
		body        []byte
	}
	targets := []target{
		{"responses", "input", buildResponses(req, "openai/gpt-6.3-astra-discount", "api.x6.ai", false)},
		{"chat", "messages", buildChat(req, "openai/gpt-6.3-astra-discount", "api.x6.ai", false)},
		{"anthropic", "messages", buildAnthropic(req, "openai/gpt-6.3-astra-discount")},
	}
	for _, tg := range targets {
		prepped := caps.Prepare(tg.proto, tg.body)
		if !gjson.ValidBytes(prepped) {
			t.Fatalf("%s: prepared body is not JSON: %s", tg.proto, prepped)
		}
		calls := 0
		gjson.GetBytes(prepped, tg.list).ForEach(func(k, v gjson.Result) bool {
			if c := v.Get("content"); c.Exists() && c.Type == gjson.Null {
				t.Errorf("%s: %s[%d] has content:null: %s", tg.proto, tg.list, k.Int(), v.Raw)
			}
			if tg.proto == "anthropic" {
				if c := v.Get("content"); !c.Exists() || (c.IsArray() && len(c.Array()) == 0) {
					t.Errorf("anthropic: messages[%d] has no content: %s", k.Int(), v.Raw)
				}
			}
			if tg.proto == "responses" && v.Get("type").String() == "message" && v.Get("role").String() == "assistant" {
				if !v.Get("content").IsArray() || len(v.Get("content").Array()) == 0 {
					t.Errorf("responses: assistant item without content: %s", v.Raw)
				}
			}
			switch {
			case v.Get("type").String() == "function_call":
				calls++
			case v.Get("tool_calls").Exists():
				calls += len(v.Get("tool_calls").Array())
			case v.Get("content").IsArray():
				v.Get("content").ForEach(func(_, b gjson.Result) bool {
					if b.Get("type").String() == "tool_use" {
						calls++
					}
					return true
				})
			}
			return true
		})
		if calls != 4 {
			t.Errorf("%s: want the 4 tool calls kept, got %d: %s", tg.proto, calls, prepped)
		}
	}
}
