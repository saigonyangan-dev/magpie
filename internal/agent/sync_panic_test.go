package agent

import "testing"

// A panic in one agent's sync is logged and swallowed. Startup runs
// SyncCatalog in the background; an unrecovered panic there takes the
// launcher down.
func TestSyncOneSurvivesPanic(t *testing.T) {
	syncOne(&Agent{ID: "boom", Sync: func() error { panic("index out of range [43] with length 43") }}, false)
}
