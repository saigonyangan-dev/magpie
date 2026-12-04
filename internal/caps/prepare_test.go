package caps

import (
	"strings"
	"testing"
)

func TestBlankUserBecomesADot(t *testing.T) {
	in := []byte(`{"model":"m","messages":[{"role":"user","content":"  "}]}`)
	out := string(Prepare("chat", in))
	if !strings.Contains(out, `"content":"."`) {
		t.Fatalf("blank user was not replaced: %s", out)
	}
	blocks := []byte(`{"model":"m","messages":[{"role":"user","content":[{"type":"text","text":"   "}]}]}`)
	out = string(Prepare("anthropic", blocks))
	if !strings.Contains(out, `"text":"."`) {
		t.Fatalf("blank anthropic block was not replaced: %s", out)
	}
	empty := []byte(`{"model":"m","messages":[]}`)
	out = string(Prepare("chat", empty))
	if !strings.Contains(out, `"role":"user"`) || !strings.Contains(out, `"content":"."`) {
		t.Fatalf("empty messages were not given a user turn: %s", out)
	}
	resp := []byte(`{"model":"m","input":[{"type":"message","role":"user","content":[{"type":"input_text","text":"  "}]}]}`)
	out = string(Prepare("responses", resp))
	if !strings.Contains(out, `"text":"."`) {
		t.Fatalf("blank responses text was not replaced: %s", out)
	}
}

func TestStreamingChatAsksForUsage(t *testing.T) {
	in := []byte(`{"model":"m","stream":true,"messages":[{"role":"user","content":"hi"}]}`)
	out := string(Prepare("chat", in))
	if !strings.Contains(out, `"include_usage":true`) {
		t.Fatalf("usage was not requested: %s", out)
	}
	again := Prepare("chat", []byte(out))
	if string(again) != out && !strings.Contains(string(again), `"include_usage":true`) {
		t.Fatalf("second prepare dropped usage: %s", again)
	}
	whole := string(Prepare("chat", []byte(`{"model":"m","messages":[{"role":"user","content":"hi"}]}`)))
	if strings.Contains(whole, "include_usage") {
		t.Fatalf("a whole reply was asked to stream usage: %s", whole)
	}
}

func TestToolOutputIsNotGivenAContentField(t *testing.T) {
	in := []byte(`{"model":"m","input":[{"type":"message","role":"user","content":[{"type":"input_text","text":"go"}]},{"type":"function_call","call_id":"c1","name":"read","arguments":"{}"},{"type":"function_call_output","call_id":"c1","output":"line"}]}`)
	out := string(Prepare("responses", in))
	if strings.Contains(out, `"type":"function_call_output"`) && strings.Contains(out, `"content"`) {
		// content is allowed on the user message only
		if strings.Count(out, `"content"`) != 1 {
			t.Fatalf("a tool item gained content: %s", out)
		}
	}
	if !strings.Contains(out, `"output":"line"`) {
		t.Fatalf("tool output was dropped: %s", out)
	}
	if out != string(in) {
		t.Fatalf("tool exchange was rewritten: %s", out)
	}
}

func TestRealTextIsLeftAlone(t *testing.T) {
	in := []byte(`{"model":"m","messages":[{"role":"user","content":"hi"}]}`)
	if string(Prepare("chat", in)) != string(in) {
		t.Fatalf("text changed: %s", Prepare("chat", in))
	}
}
