package provider

import (
	"slices"
	"testing"
)

// Codex's effort menu is the vendor's reasoning_efforts, including a Claude
// name whose own table says it takes none, and including none when the
// list named none. It is not a pattern on the id.
func TestCodexEffortsFollowTheVendorList(t *testing.T) {
	e := Entry{ID: "x6-relay/anthropic/claude-sonnet-4-5-discount", Model: "anthropic/claude-sonnet-4-5-discount",
		Efforts: []string{"low", "high", "max"}, EffortsKnown: true}
	if got := CodexEfforts(e); !slices.Equal(got, e.Efforts) {
		t.Fatalf("sonnet: %v", got)
	}
	none := e
	none.Efforts = nil
	if got := CodexEfforts(none); len(got) != 0 {
		t.Fatalf("named none: %v", got)
	}
}
