package gateway

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/provider"
)

func TestUsageFillAddsAChatFrameBeforeDone(t *testing.T) {
	var buf bytes.Buffer
	rec := &bufWriter{buf: &buf}
	u := &usageFill{w: rec, proto: provider.Chat, sse: true, inTok: 3}
	in := "data: {\"choices\":[{\"delta\":{\"content\":\"ok\"}}]}\n\ndata: [DONE]\n\n"
	if _, err := u.Write([]byte(in)); err != nil {
		t.Fatal(err)
	}
	u.finish()
	if !bytes.Contains(buf.Bytes(), []byte(`"prompt_tokens"`)) || !bytes.Contains(buf.Bytes(), []byte("[DONE]")) {
		t.Fatalf("usage missing: %s", buf.Bytes())
	}
	if bytes.Index(buf.Bytes(), []byte(`"prompt_tokens"`)) > bytes.Index(buf.Bytes(), []byte("[DONE]")) {
		t.Fatalf("usage followed [DONE]: %s", buf.Bytes())
	}
}

func TestUsageFillLeavesACountedReply(t *testing.T) {
	var buf bytes.Buffer
	u := &usageFill{w: &bufWriter{buf: &buf}, proto: provider.Chat, sse: true, inTok: 3}
	in := "data: {\"choices\":[{\"delta\":{\"content\":\"ok\"}}],\"usage\":{\"prompt_tokens\":9,\"completion_tokens\":1}}\n\ndata: [DONE]\n\n"
	if _, err := u.Write([]byte(in)); err != nil {
		t.Fatal(err)
	}
	u.finish()
	if strings.Count(string(buf.Bytes()), `"prompt_tokens"`) != 1 {
		t.Fatalf("usage was invented beside a real count: %s", buf.Bytes())
	}
}

func TestUsageFillOnAWholeReplyInPieces(t *testing.T) {
	cases := []struct {
		proto provider.Protocol
		body  string
		want  string
	}{
		{provider.Chat, `{"choices":[{"message":{"content":"ok"}}]}`, `"prompt_tokens"`},
		{provider.Anthropic, `{"content":[{"type":"text","text":"ok"}]}`, `"input_tokens"`},
		{provider.Responses, `{"output":[{"type":"message","content":[{"type":"output_text","text":"ok"}]}]}`, `"input_tokens"`},
		{provider.Gemini, `{"candidates":[{"content":{"parts":[{"text":"ok"}]}}]}`, `"usageMetadata"`},
	}
	for _, c := range cases {
		var buf bytes.Buffer
		u := &usageFill{w: &bufWriter{buf: &buf}, proto: c.proto, inTok: 4}
		mid := len(c.body) / 2
		if _, err := u.Write([]byte(c.body[:mid])); err != nil {
			t.Fatal(err)
		}
		if _, err := u.Write([]byte(c.body[mid:])); err != nil {
			t.Fatal(err)
		}
		if buf.Len() != 0 {
			t.Fatalf("%s wrote before the reply ended: %s", c.proto, buf.Bytes())
		}
		u.finish()
		if !bytes.Contains(buf.Bytes(), []byte(c.want)) {
			t.Fatalf("%s usage missing: %s", c.proto, buf.Bytes())
		}
	}
}

func TestUsageFillStreamsEveryProtocol(t *testing.T) {
	cases := []struct {
		proto provider.Protocol
		in    string
		want  string
	}{
		{provider.Chat, "data: {\"choices\":[{\"delta\":{\"content\":\"ok\"}}]}\n\ndata: [DONE]\n\n", `"prompt_tokens"`},
		{provider.Anthropic, "event: message_stop\ndata: {\"type\":\"message_stop\"}\n\n", `"input_tokens"`},
		{provider.Responses, "data: {\"type\":\"response.completed\",\"response\":{\"id\":\"r\",\"status\":\"completed\"}}\n\n", `"input_tokens"`},
		{provider.Gemini, "data: {\"candidates\":[{\"content\":{\"parts\":[{\"text\":\"ok\"}]}}]}\n\ndata: [DONE]\n\n", `"usageMetadata"`},
	}
	for _, c := range cases {
		var buf bytes.Buffer
		u := &usageFill{w: &bufWriter{buf: &buf}, proto: c.proto, sse: true, inTok: 4}
		if _, err := u.Write([]byte(c.in)); err != nil {
			t.Fatal(err)
		}
		u.finish()
		if !bytes.Contains(buf.Bytes(), []byte(c.want)) {
			t.Fatalf("%s usage missing: %s", c.proto, buf.Bytes())
		}
	}
}

func TestRelayUsageReachesTheClient(t *testing.T) {
	fresh(t)
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		io.WriteString(w, "data: {\"choices\":[{\"index\":0,\"delta\":{\"content\":\"ok\"}}]}\n\ndata: {\"choices\":[{\"index\":0,\"delta\":{},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
	}))
	t.Cleanup(up.Close)
	if err := provider.Save(provider.Provider{ID: "x6-relay", Name: "X6", Preset: "x6-relay", Key: "k", Chat: up.URL + "/v1", Models: []string{"m"}}); err != nil {
		t.Fatal(err)
	}
	code, body := postAs(t, New(), "", `{"model":"x6-relay/m","stream":true,"messages":[{"role":"user","content":"hi"}]}`)
	if code != 200 || !strings.Contains(body, "ok") || !strings.Contains(body, `"prompt_tokens"`) {
		t.Fatalf("%d %s", code, body)
	}
}

func TestRelayWholeReplyGainsUsage(t *testing.T) {
	fresh(t)
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"id":"c","choices":[{"index":0,"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}]}`)
	}))
	t.Cleanup(up.Close)
	if err := provider.Save(provider.Provider{ID: "x6-relay", Name: "X6", Preset: "x6-relay", Key: "k", Chat: up.URL + "/v1", Models: []string{"m"}}); err != nil {
		t.Fatal(err)
	}
	code, body := postAs(t, New(), "", `{"model":"x6-relay/m","messages":[{"role":"user","content":"hi"}]}`)
	if code != 200 || !strings.Contains(body, "ok") || !strings.Contains(body, `"prompt_tokens"`) {
		t.Fatalf("%d %s", code, body)
	}
}

type bufWriter struct {
	buf    *bytes.Buffer
	header http.Header
	code   int
}

func (b *bufWriter) Header() http.Header {
	if b.header == nil {
		b.header = http.Header{}
	}
	return b.header
}

func (b *bufWriter) Write(p []byte) (int, error) { return b.buf.Write(p) }

func (b *bufWriter) WriteHeader(code int) { b.code = code }
