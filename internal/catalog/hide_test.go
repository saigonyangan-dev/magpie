package catalog

import "testing"

func TestHiddenModelIsLeftOutOfTheSavedList(t *testing.T) {
	prev := hiddenModel
	hiddenModel = func(id string) bool { return id == "tencent/hy3-discount" }
	t.Cleanup(func() { hiddenModel = prev })
	if err := SaveLive("hide-test", "https://example.test/v1", []Model{
		{ID: "tencent/hy3-discount"},
		{ID: "openai/gpt-6-sol-discount"},
	}); err != nil {
		t.Fatal(err)
	}
	ms, _, ok := Live("hide-test")
	if !ok || len(ms) != 1 || ms[0].ID != "openai/gpt-6-sol-discount" {
		var ids []string
		for _, m := range ms {
			ids = append(ids, m.ID)
		}
		t.Fatalf("list %v ok %v", ids, ok)
	}
	all, ok := LiveAll("hide-test")
	if !ok || len(all) != 1 || all[0].ID != "openai/gpt-6-sol-discount" {
		t.Fatalf("all %+v", all)
	}
}
