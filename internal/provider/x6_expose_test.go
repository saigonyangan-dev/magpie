//go:build !relayonly

package provider

import (
	"fmt"
	"testing"

	"github.com/yetone/magpie/internal/catalog"
)

// Without the relay build, the X6 preset is capped like any other
// provider: nothing picked serves the first manyModels.
func TestX6RelayCappedLikeAnyProvider(t *testing.T) {
	azureHome(t)
	ms := make([]catalog.Model, 43)
	for i := range ms {
		ms[i] = catalog.Model{ID: fmt.Sprintf("vendor/m%d", i)}
	}
	p := Provider{ID: "x6-relay", Name: "X6 Relay", Preset: "x6-relay", Key: "sk-x", Chat: "https://api.x6.ai/v1"}
	if err := Save(p); err != nil {
		t.Fatal(err)
	}
	if err := catalog.SaveLive(p.ID, p.Chat, ms); err != nil {
		t.Fatal(err)
	}
	got, err := Find("x6-relay")
	if err != nil {
		t.Fatal(err)
	}
	if n := len(got.Exposed()); n != manyModels {
		t.Fatalf("exposed %d, want the first %d", n, manyModels)
	}
}
