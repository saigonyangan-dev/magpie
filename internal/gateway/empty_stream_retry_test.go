package gateway

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yetone/magpie/internal/provider"
)

// A Responses upstream that closes after keepalive comments said nothing.
// The chat client is asked again, and the second stream's text is the reply.
func TestCommentOnlyStreamIsAskedAgain(t *testing.T) {
	fresh(t)
	keep := ": keepalive"
	up := &scripted{replies: []reply{
		{200, "text/event-stream", sse(keep, keep, keep)},
		{200, "text/event-stream", sse(
			`event: response.output_text.delta`+"\n"+`data: {"type":"response.output_text.delta","delta":"ok"}`,
			`event: response.completed`+"\n"+`data: {"type":"response.completed","response":{"id":"r1","status":"completed","output":[{"type":"message","content":[{"type":"output_text","text":"ok"}]}]}}`,
		)},
	}}
	scriptedOn(t, "a", provider.Responses, up)
	code, body := postAs(t, New(), "", `{"model":"a/m","stream":true,"messages":[{"role":"user","content":"hi"}]}`)
	if code != 200 || !strings.Contains(body, "ok") || up.n != 2 {
		t.Fatalf("%d asked %d\n%s", code, up.n, body)
	}
}

// A 200 whose whole body is keepalive comments is not an answer either.
func TestCommentOnlyBodyIsAskedAgain(t *testing.T) {
	fresh(t)
	up := &scripted{replies: []reply{
		{200, "text/plain", ": keepalive\n: keepalive\n"},
		{200, "application/json", chatOK},
	}}
	scriptedOn(t, "a", provider.Chat, up)
	code, body := postAs(t, New(), "", `{"model":"a/m","messages":[{"role":"user","content":"hi"}]}`)
	if code != 200 || !strings.Contains(body, "hello") || up.n != 2 {
		t.Fatalf("%d asked %d\n%s", code, up.n, body)
	}
}

// A stream that stays open and sends only comments is asked again once
// the hold runs out, and the second stream's text is the reply.
func TestCommentOnlyHeldTooLongIsAskedAgain(t *testing.T) {
	fresh(t)
	old, watch := holdLongest, watchEvery
	holdLongest, watchEvery = 40*time.Millisecond, 10*time.Millisecond
	t.Cleanup(func() { holdLongest, watchEvery = old, watch })
	var n int
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n++
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		if n == 1 {
			io.WriteString(w, ": keepalive\n")
			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
			time.Sleep(300 * time.Millisecond)
			return
		}
		io.WriteString(w, sse(
			`data: {"choices":[{"index":0,"delta":{"content":"ok"}}]}`,
			`data: {"choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}`,
			`data: [DONE]`,
		))
	}))
	t.Cleanup(up.Close)
	if err := provider.Save(provider.Provider{ID: "a", Name: "A", Key: "k", Chat: up.URL + "/v1", Models: []string{"m"}}); err != nil {
		t.Fatal(err)
	}
	code, body := postAs(t, New(), "", `{"model":"a/m","stream":true,"messages":[{"role":"user","content":"hi"}]}`)
	if code != 200 || !strings.Contains(body, "ok") || n < 2 {
		t.Fatalf("%d asked %d\n%s", code, n, body)
	}
}

// A Responses stream that stays open and sends only comments is asked
// again at holdLongest, not held for the long lead while the client is
// kept alive. Codex counts events, not comments, and times out if the
// next protocol is not tried.
func TestSilentStreamIsAskedAgainWhileTheClientIsKeptAlive(t *testing.T) {
	fresh(t)
	old, watch := holdLongest, watchEvery
	holdLongest, watchEvery = 40*time.Millisecond, 10*time.Millisecond
	t.Cleanup(func() { holdLongest, watchEvery = old, watch })
	var n int
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n++
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		if n == 1 {
			io.WriteString(w, ": keepalive\n")
			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
			<-r.Context().Done()
			return
		}
		io.WriteString(w, sse(
			`data: {"choices":[{"index":0,"delta":{"content":"ok"}}]}`,
			`data: {"choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}`,
			`data: [DONE]`,
		))
	}))
	t.Cleanup(up.Close)
	if err := provider.Save(provider.Provider{ID: "a", Name: "A", Key: "k", Chat: up.URL + "/v1", Models: []string{"m"}}); err != nil {
		t.Fatal(err)
	}
	code, body := postAs(t, New(), "", `{"model":"a/m","stream":true,"messages":[{"role":"user","content":"hi"}]}`)
	if code != 200 || !strings.Contains(body, "ok") || n < 2 {
		t.Fatalf("%d asked %d\n%s", code, n, body)
	}
}

// A reply that said something is not asked again for this.
func TestCommentOnlyDoesNotRetryARealReply(t *testing.T) {
	fresh(t)
	up := &scripted{replies: []reply{{200, "application/json", chatOK}}}
	scriptedOn(t, "a", provider.Chat, up)
	code, body := postAs(t, New(), "", `{"model":"a/m","messages":[{"role":"user","content":"hi"}]}`)
	if code != 200 || !strings.Contains(body, "hello") || up.n != 1 {
		t.Fatalf("%d asked %d\n%s", code, up.n, body)
	}
}
