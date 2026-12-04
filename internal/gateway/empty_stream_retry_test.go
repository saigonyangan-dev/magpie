package gateway

import (
	"strings"
	"testing"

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

// Every try that closes after keepalive comments is still not a reply.
// The client gets an error it can retry, not a 200 made only of comments.
func TestCommentOnlyTwiceIsAnError(t *testing.T) {
	fresh(t)
	keep := ": keepalive"
	up := &scripted{replies: []reply{
		{200, "text/event-stream", sse(keep, keep)},
		{200, "text/event-stream", sse(keep, keep)},
		{200, "text/event-stream", sse(keep, keep)},
	}}
	scriptedOn(t, "a", provider.Responses, up)
	code, body := postAs(t, New(), "", `{"model":"a/m","stream":true,"messages":[{"role":"user","content":"hi"}]}`)
	if up.n < 2 {
		t.Fatalf("asked %d, want a retry\n%d %s", up.n, code, body)
	}
	if code == 200 && !strings.Contains(body, "data:") {
		t.Fatalf("comment-only 200\n%s", body)
	}
	if !strings.Contains(body, "empty reply") && !strings.Contains(body, "error") {
		t.Fatalf("%d asked %d\n%s", code, up.n, body)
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
