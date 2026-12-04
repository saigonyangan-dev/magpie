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
	if !grok.Images || grok.ImageInput == nil || !*grok.ImageInput {
		t.Fatalf("grok was listed text-only: %+v", grok)
	}
	qwen := Model{ID: "qwen/qwen3.8-flash-discount", Images: true, ImageInput: &yes}
	applyCaps(&qwen)
	if !qwen.Images || qwen.ImageInput == nil || !*qwen.ImageInput {
		t.Fatalf("qwen 3.8 was listed text-only: %+v", qwen)
	}
	for _, id := range []string{"tencent/hy3-discount", "zhipu/glm-5.3-discount"} {
		m := Model{ID: id, Images: true, ImageInput: &yes, InputModalities: []string{"text", "image"}}
		applyCaps(&m)
		if m.Images || m.ImageInput == nil || *m.ImageInput {
			t.Fatalf("%s still advertises images: %+v", id, m)
		}
	}
}
