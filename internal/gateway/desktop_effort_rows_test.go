//go:build relayonly

package gateway

import (
	"fmt"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/provider"
)

// The startup crash: DesktopInferenceModels indexed the catalog with the
// menu-row number. A relay list expands 43 models into more rows than that.
func TestDesktopInferenceModelsSurvivesEffortRows(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", home+"/.config")
	models := make([]string, 43)
	for i := range models {
		models[i] = fmt.Sprintf("vendor/model-%02d", i)
	}
	if err := provider.Save(provider.Provider{ID: "x6-relay", Name: "X6", Chat: "http://127.0.0.1:1/v1", Key: "k", Models: models}); err != nil {
		t.Fatal(err)
	}
	var first string
	n := 0
	for _, e := range provider.Catalog() {
		if e.Provider == nil || e.Provider.ID != "x6-relay" {
			continue
		}
		if first == "" {
			first = e.ID
		}
		if n < 20 {
			if err := provider.SetModelEfforts(e.ID, []string{"low", "high", "max"}); err != nil {
				t.Fatal(err)
			}
		}
		n++
	}
	if n != 43 {
		t.Fatalf("catalog has %d x6 models, want 43", n)
	}
	if err := SetDesktopTier("opus", first); err != nil {
		t.Fatal(err)
	}
	shown, _ := provider.CatalogFor("claude-desktop")
	if len(shown) != 43 {
		t.Fatalf("desktop catalog %d, want 43", len(shown))
	}
	rows := desktopModels(shown, true)
	if len(rows) <= len(shown) {
		t.Fatalf("rows %d, catalog %d: effort rows were not added", len(rows), len(shown))
	}
	list, ok := DesktopInferenceModels()
	if !ok {
		t.Fatal("DesktopInferenceModels not ok")
	}
	if len(list) != len(rows) {
		t.Fatalf("inferenceModels %d, menu rows %d", len(list), len(rows))
	}
	high := 0
	for _, e := range list {
		name := fmt.Sprint(e["labelOverride"])
		if strings.Contains(name, " · High") {
			high++
		}
		if strings.Contains(name, "magpie") {
			t.Fatalf("name %q", name)
		}
	}
	if high == 0 {
		t.Fatal("no High row")
	}
}
