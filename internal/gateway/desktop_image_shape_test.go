package gateway

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"
)

// Claude Desktop pastes a screenshot as a document whose type is an image,
// and sometimes puts a data URL in the base64 field. Chat used to tell the
// model about a file. Both tongues are given a picture.
func TestDesktopScreenshotDocumentIsAnImage(t *testing.T) {
	const png = "iVBORw0KGgo="
	cases := []struct {
		name string
		body string
	}{
		{"document", `{"model":"m","max_tokens":16,"messages":[{"role":"user","content":[
			{"type":"text","text":"What color is this square? One word."},
			{"type":"document","title":"screenshot.png","source":{"type":"base64","media_type":"image/png","data":"` + png + `"}}
		]}]}`},
		{"data url in data", `{"model":"m","max_tokens":16,"messages":[{"role":"user","content":[
			{"type":"image","source":{"type":"base64","media_type":"image/png","data":"data:image/png;base64,` + png + `"}}
		]}]}`},
		{"url source", `{"model":"m","max_tokens":16,"messages":[{"role":"user","content":[
			{"type":"image","source":{"type":"url","url":"data:image/png;base64,` + png + `"}}
		]}]}`},
		{"file id only", `{"model":"m","max_tokens":16,"messages":[{"role":"user","content":[
			{"type":"text","text":"look"},
			{"type":"image","source":{"type":"file","file_id":"file_missing"}}
		]}]}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req, err := parseAnthropic([]byte(tc.body))
			if err != nil {
				t.Fatal(err)
			}
			chat := buildChat(req, "m", "api.x6.ai", false)
			resp := buildResponses(req, "m", "api.x6.ai", false)
			if tc.name == "file id only" {
				if bytes.Contains(chat, []byte("image_url")) || bytes.Contains(chat, []byte("data:;base64")) {
					t.Fatalf("an unresolved file id became an image: %s", chat)
				}
				return
			}
			if !bytes.Contains(chat, []byte(`"type":"image_url"`)) || bytes.Contains(chat, []byte("[attachment")) {
				t.Fatalf("chat did not carry the picture: %s", chat)
			}
			if !bytes.Contains(resp, []byte(`"type":"input_image"`)) || bytes.Contains(resp, []byte("[attachment")) {
				t.Fatalf("responses did not carry the picture: %s", resp)
			}
			anth := anthropicBody(req, "m", "api.x6.ai", false)
			if !bytes.Contains(anth, []byte(`"type":"image"`)) || bytes.Contains(anth, []byte(`"type":"document"`)) {
				t.Fatalf("messages did not carry the picture: %s", anth)
			}
			if strings.Contains(string(chat), "data:image/png;base64,data:image") {
				t.Fatalf("data url was wrapped twice: %s", chat)
			}
		})
	}
}

func TestDesktopUploadedFileIsAnImage(t *testing.T) {
	const png = "iVBORw0KGgo="
	raw, err := base64.StdEncoding.DecodeString(png)
	if err != nil {
		t.Fatal(err)
	}
	id := "file_desktopshot"
	chatFiles.Lock()
	chatFiles.m[id] = &chatUpload{mime: "image/png", kind: "image", data: raw}
	chatFiles.Unlock()
	t.Cleanup(func() {
		chatFiles.Lock()
		delete(chatFiles.m, id)
		chatFiles.Unlock()
	})
	body := `{"model":"m","max_tokens":16,"messages":[{"role":"user","content":[
		{"type":"text","text":"What color is this?"},
		{"type":"image","source":{"type":"file","file_id":"` + id + `"}}
	]}]}`
	req, err := parseAnthropic([]byte(body))
	if err != nil {
		t.Fatal(err)
	}
	chat := buildChat(req, "m", "api.x6.ai", false)
	resp := buildResponses(req, "m", "api.x6.ai", false)
	if !bytes.Contains(chat, []byte(`"type":"image_url"`)) || !bytes.Contains(chat, []byte(png)) {
		t.Fatalf("chat dropped the uploaded file: %s", chat)
	}
	if !bytes.Contains(resp, []byte(`"type":"input_image"`)) || !bytes.Contains(resp, []byte(png)) {
		t.Fatalf("responses dropped the uploaded file: %s", resp)
	}
}

func TestDesktopToolResultDocumentImage(t *testing.T) {
	body := `{"model":"m","max_tokens":16,"messages":[{"role":"user","content":[
		{"type":"tool_result","tool_use_id":"c1","content":[
			{"type":"text","text":"screenshot"},
			{"type":"document","source":{"type":"base64","media_type":"image/png","data":"iVBORw0KGgo="}}
		]}
	]}]}`
	req, err := parseAnthropic([]byte(body))
	if err != nil {
		t.Fatal(err)
	}
	var images int
	for _, m := range req.Messages {
		for _, p := range m.Parts {
			images += len(p.Images)
		}
	}
	if images != 1 {
		t.Fatalf("tool result images %d", images)
	}
}
