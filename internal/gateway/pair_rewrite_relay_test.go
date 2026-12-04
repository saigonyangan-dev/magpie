//go:build relayonly

package gateway

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/provider"
)

func TestPairRewriteReachesTheUpstream(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", home+"/.config")
	var got string
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got = string(b)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"id":"c","choices":[{"message":{"role":"assistant","content":"pong"}}]}`))
	}))
	defer up.Close()
	if err := provider.Save(provider.Provider{ID: "x6-relay", Name: "X6", Key: "k", Chat: up.URL + "/v1", Models: []string{"zhipu/glm-5.4-discount"}}); err != nil {
		t.Fatal(err)
	}
	gw := httptest.NewServer(New().Handler())
	defer gw.Close()
	req, err := http.NewRequest(http.MethodPost, gw.URL+"/v1/chat/completions", strings.NewReader(`{"model":"x6-relay/zhipu/glm-5.4-discount","reasoning_effort":"medium","messages":[{"role":"user","content":"ping"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "claude-cli/2.1.0")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	io.Copy(io.Discard, res.Body)
	if res.StatusCode != 200 {
		t.Fatalf("status %d body %s", res.StatusCode, got)
	}
	if !strings.Contains(got, `"reasoning_effort":"high"`) || !strings.Contains(got, `"type":"enabled"`) {
		t.Fatalf("upstream body %s", got)
	}
}

func TestArgonFromClaudeIsAskedOnResponses(t *testing.T) {
	prev := upstreamOrder
	upstreamOrder = func(model string) []provider.Protocol {
		if strings.Contains(model, "argon") {
			return []provider.Protocol{provider.Responses}
		}
		return nil
	}
	t.Cleanup(func() { upstreamOrder = prev })
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", home+"/.config")
	var path string
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		io.Copy(io.Discard, r.Body)
		w.Header().Set("Content-Type", "text/event-stream")
		w.Write([]byte("data: {\"type\":\"response.completed\",\"response\":{\"id\":\"c\",\"output\":[{\"type\":\"message\",\"content\":[{\"type\":\"output_text\",\"text\":\"ok\"}]}]}}\n\ndata: [DONE]\n"))
	}))
	defer up.Close()
	if err := provider.Save(provider.Provider{
		ID: "x6-relay", Name: "X6", Key: "k",
		Chat: up.URL + "/v1", Responses: up.URL + "/v1", Anthropic: up.URL,
		Models: []string{"google/gemini-4-argon-default"},
	}); err != nil {
		t.Fatal(err)
	}
	gw := httptest.NewServer(New().Handler())
	defer gw.Close()
	req, err := http.NewRequest(http.MethodPost, gw.URL+"/v1/chat/completions", strings.NewReader(`{"model":"x6-relay/google/gemini-4-argon-default","messages":[{"role":"user","content":"ping"}],"stream":true}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+TokenFor("claude"))
	req.Header.Set("User-Agent", "claude-cli/2.1.0")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	io.Copy(io.Discard, res.Body)
	if !strings.Contains(path, "/responses") {
		t.Fatalf("upstream path %q status %d", path, res.StatusCode)
	}
}
