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

func TestDesktopDocumentReachesUpstreamAsAnImage(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", home+"/.config")
	var path, got string
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		path, got = r.URL.Path, string(b)
		w.Header().Set("Content-Type", "text/event-stream")
		w.Write([]byte("data: {\"type\":\"message_stop\"}\n\n"))
	}))
	defer up.Close()
	if err := provider.Save(provider.Provider{
		ID: "x6-relay", Name: "X6", Key: "k",
		Chat: up.URL + "/v1", Responses: up.URL + "/v1", Anthropic: up.URL,
		Models: []string{"anthropic/claude-haiku-5-5-discount"},
	}); err != nil {
		t.Fatal(err)
	}
	gw := httptest.NewServer(New().Handler())
	defer gw.Close()
	body := `{"model":"x6-relay/anthropic/claude-haiku-5-5-discount","max_tokens":64,"stream":true,"messages":[{"role":"user","content":[{"type":"text","text":"color"},{"type":"document","title":"screenshot.png","source":{"type":"base64","media_type":"image/png","data":"iVBORw0KGgo="}}]}]}`
	req, err := http.NewRequest(http.MethodPost, gw.URL+"/v1/messages", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer local")
	req.Header.Set("User-Agent", "Mozilla/5.0 Claude-Desktop")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	io.Copy(io.Discard, res.Body)
	if strings.Contains(got, `"file_data"`) || strings.Contains(got, `"type":"document"`) {
		t.Fatalf("path %s still a file: %s", path, got)
	}
	if !strings.Contains(got, "iVBORw0KGgo=") || (!strings.Contains(got, `"type":"image"`) && !strings.Contains(got, `"input_image"`) && !strings.Contains(got, `"image_url"`)) {
		t.Fatalf("path %s status %d body %s", path, res.StatusCode, got)
	}
}
