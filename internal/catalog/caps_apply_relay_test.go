//go:build relayonly

package catalog

import "testing"

func TestRulesTextOnlyClearsAListedImage(t *testing.T) {
	yes := true
	m := Model{ID: "deepseek/deepseek-v4-pro-discount", Images: true, ImageInput: &yes, InputModalities: []string{"text", "image"}}
	applyCaps(&m)
	if m.Images || m.ImageInput == nil || *m.ImageInput {
		t.Fatalf("deepseek-v4-pro still advertises images: %+v", m)
	}
	for _, s := range m.InputModalities {
		if s == "image" {
			t.Fatalf("image modality kept: %v", m.InputModalities)
		}
	}
	grok := Model{ID: "xai/grok-4.5-discount", Images: true, ImageInput: &yes, InputModalities: []string{"text", "image"}}
	applyCaps(&grok)
	if grok.Images || grok.ImageInput == nil || *grok.ImageInput {
		t.Fatalf("stripped grok still advertises images: %+v", grok)
	}
	qwen := Model{ID: "qwen/qwen3.8-flash-discount", Images: true, ImageInput: &yes}
	applyCaps(&qwen)
	if qwen.Images || qwen.ImageInput == nil || *qwen.ImageInput {
		t.Fatalf("stripped qwen still advertises images: %+v", qwen)
	}
}
