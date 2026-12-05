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

func TestRelayRulesSendClaudeToMessagesAndArgonToResponses(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", home+"/.config")
	var path string
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		io.Copy(io.Discard, r.Body)
		if strings.Contains(r.URL.Path, "/messages") {
			w.Header().Set("Content-Type", "text/event-stream")
			w.Write([]byte("event: message_start\ndata: {\"type\":\"message_start\",\"message\":{\"id\":\"m\",\"type\":\"message\",\"role\":\"assistant\",\"content\":[],\"usage\":{\"input_tokens\":1,\"output_tokens\":1}}}\n\nevent: content_block_delta\ndata: {\"type\":\"content_block_delta\",\"index\":0,\"delta\":{\"type\":\"text_delta\",\"text\":\"ok\"}}\n\nevent: message_stop\ndata: {\"type\":\"message_stop\"}\n\n"))
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Write([]byte("data: {\"type\":\"response.completed\",\"response\":{\"id\":\"c\",\"output\":[{\"type\":\"message\",\"content\":[{\"type\":\"output_text\",\"text\":\"ok\"}]}]}}\n\ndata: [DONE]\n"))
	}))
	defer up.Close()
	if err := provider.Save(provider.Provider{
		ID: "x6-relay", Name: "X6", Key: "k",
		Chat: up.URL + "/v1", Responses: up.URL + "/v1", Anthropic: up.URL,
		Models: []string{"anthropic/claude-opus-5-5-discount", "google/gemini-4-argon-default"},
	}); err != nil {
		t.Fatal(err)
	}
	gw := httptest.NewServer(New().Handler())
	defer gw.Close()
	send := func(urlPath, body, ua string) {
		t.Helper()
		path = ""
		req, err := http.NewRequest(http.MethodPost, gw.URL+urlPath, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+TokenFor("opencode"))
		req.Header.Set("User-Agent", ua)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		io.Copy(io.Discard, res.Body)
		if res.StatusCode != 200 {
			t.Fatalf("%s status %d upstream %s", urlPath, res.StatusCode, path)
		}
	}
	send("/v1/chat/completions", `{"model":"x6-relay/anthropic/claude-opus-5-5-discount","messages":[{"role":"user","content":"ping"}],"stream":true}`, "opencode/1.0.0")
	if !strings.Contains(path, "/messages") {
		t.Fatalf("claude upstream %s", path)
	}
	send("/v1/messages", `{"model":"x6-relay/google/gemini-4-argon-default","max_tokens":32,"stream":true,"messages":[{"role":"user","content":"ping"}]}`, "claude-cli/2.1.0")
	if !strings.Contains(path, "/responses") {
		t.Fatalf("argon upstream %s", path)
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

func TestRelayLowersAMaxTokensAboveTheModel(t *testing.T) {
	fresh(t)
	var got string
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got = string(b)
		if strings.Contains(got, `"stream":true`) {
			w.Header().Set("Content-Type", "text/event-stream")
			io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"ok\"}}]}\n\ndata: [DONE]\n\n")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"id":"c","choices":[{"message":{"role":"assistant","content":"ok"}}]}`)
	}))
	t.Cleanup(up.Close)
	if err := provider.Save(provider.Provider{
		ID: "x6-relay", Name: "X6", Preset: "x6-relay", Key: "k",
		Chat: up.URL + "/v1", Models: []string{"deepseek/deepseek-v4-pro-discount"},
	}); err != nil {
		t.Fatal(err)
	}
	code, body := postAs(t, New(), "", `{"model":"x6-relay/deepseek/deepseek-v4-pro-discount","max_tokens":1000000,"messages":[{"role":"user","content":"hi"}]}`)
	if code != 200 || !strings.Contains(body, "ok") {
		t.Fatalf("%d %s", code, body)
	}
	if !strings.Contains(got, `"max_tokens":384000`) && !strings.Contains(got, `"max_output_tokens":384000`) {
		t.Fatalf("max_tokens was not lowered: %s", got)
	}
}
