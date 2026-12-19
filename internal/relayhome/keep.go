package relayhome

import (
	"context"
	"log"
	"slices"
	"time"

	"github.com/yetone/magpie/internal/agent"
	"github.com/yetone/magpie/internal/catalog"
	"github.com/yetone/magpie/internal/provider"
)

// KeepEvery is how often a signed-in launcher asks X6 for /v1/models
// again. The relay adds models between releases; asked only at login and
// on 更新, the apps connected kept the list of the day they were
// connected (WorkBuddy showing far fewer than the relay's 99).
const KeepEvery = 30 * time.Minute

// SyncWired rewrites the model lists the launcher keeps in connected apps'
// own files (WorkBuddy's models.json, OpenCode's provider block, Codex's
// catalog …) from the catalog as it is now. It is agent.SyncCatalogSoon,
// the sync a saved provider or a fetched list already starts through
// catalog.Changed; an app not connected is left alone there. Tests run it
// in place.
var SyncWired = agent.SyncCatalogSoon

// relayModels is how the keep asks: x6-relay's Fetch, which saves the list
// (catalog.SaveLive) and leaves the one saved when it fails.
var relayModels = func(ctx context.Context) error {
	p, err := provider.Find("x6-relay")
	if err != nil {
		return err
	}
	_, err = p.Fetch(ctx)
	return err
}

// liveIDs are the ids of x6-relay's saved list, in its order.
func liveIDs() []string {
	ms, _, _ := catalog.Live("x6-relay")
	ids := make([]string, 0, len(ms))
	for _, m := range ms {
		ids = append(ids, m.ID)
	}
	slices.Sort(ids)
	return ids
}

// KeepModels asks for x6-relay's model list once now and then every
// KeepEvery until ctx ends, while signedIn says an account is signed in.
// A round that fails keeps the saved list and says nothing to the user;
// one whose list differs from the one before has the connected apps
// written again (SyncWired), as 更新 and 重新接入 by hand would.
func KeepModels(ctx context.Context, signedIn func() bool) {
	t := time.NewTimer(0)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		if signedIn == nil || signedIn() {
			keepOnce(ctx)
		}
		t.Reset(KeepEvery)
	}
}

// keepOnce is one round of KeepModels: whether the list changed.
func keepOnce(ctx context.Context) bool {
	if _, err := provider.Find("x6-relay"); err != nil {
		return false // signed in, the provider not saved yet: login's settle saves it
	}
	before := liveIDs()
	c, cancel := context.WithTimeout(ctx, 45*time.Second)
	err := relayModels(c)
	cancel()
	if err != nil {
		log.Printf("relay models: %v (the saved list stays)", err)
		return false
	}
	if slices.Equal(before, liveIDs()) {
		return false
	}
	SyncWired()
	return true
}
