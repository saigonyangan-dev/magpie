//go:build relayonly

package relayhome

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/yetone/magpie/internal/agent"
	"github.com/yetone/magpie/internal/catalog"
	"github.com/yetone/magpie/internal/provider"
)

// relayModelsServer is an X6 /v1/models whose list the test changes.
func relayModelsServer(t *testing.T, ids *[]string, mu *sync.Mutex) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/models") {
			http.NotFound(w, r)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		var data []map[string]any
		for _, id := range *ids {
			data = append(data, map[string]any{"id": id, "object": "model", "owned_by": "x6"})
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"object": "list", "data": data})
	}))
	t.Cleanup(srv.Close)
	return srv
}

func workbuddyModelIDs(t *testing.T, path string) []string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var ms []map[string]any
	if err := json.Unmarshal(b, &ms); err != nil {
		t.Fatalf("%v\n%s", err, b)
	}
	var ids []string
	for _, m := range ms {
		ids = append(ids, fmt.Sprint(m["id"]))
	}
	return ids
}

func hasModel(ids []string, model string) bool {
	for _, id := range ids {
		if id == model || strings.HasSuffix(id, "/"+model) {
			return true
		}
	}
	return false
}

// A model X6 adds after WorkBuddy was connected reaches WorkBuddy's
// models.json at the next keep round, with no 更新 or 重新接入 pressed. A
// round whose list is the same writes nothing new, and one that fails
// keeps the saved list.
func TestKeepModelsAddsNewModelToWorkBuddy(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("APPDATA", filepath.Join(home, "AppData", "Roaming"))
	t.Setenv("LOCALAPPDATA", filepath.Join(home, "AppData", "Local"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	t.Setenv("WORKBUDDY_CONFIG_DIR", "")

	var mu sync.Mutex
	ids := []string{"gpt-6.3", "claude-opus-5"}
	srv := relayModelsServer(t, &ids, &mu)

	// the sync runs here, in place, and only through SyncWired
	oldSync, oldChanged := SyncWired, catalog.Changed
	SyncWired = agent.SyncCatalog
	catalog.Changed = nil
	t.Cleanup(func() { SyncWired, catalog.Changed = oldSync, oldChanged })

	p, err := provider.FromPreset("x6-relay")
	if err != nil {
		t.Fatal(err)
	}
	p.Key = "sk-test"
	p.Chat = srv.URL + "/v1"
	p.Responses = srv.URL + "/v1"
	p.Anthropic = ""
	if err := provider.Save(p); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Fetch(context.Background()); err != nil {
		t.Fatal(err)
	}

	// WorkBuddy connected, as the Connect button does
	path := filepath.Join(home, ".workbuddy", "models.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	var wb *agent.Agent
	for _, a := range agent.All() {
		if a.ID == "workbuddy" {
			wb = a
		}
	}
	if wb == nil {
		t.Fatal("no workbuddy agent")
	}
	if err := wb.Field("provider").Set("magpie"); err != nil {
		t.Fatal(err)
	}
	got := workbuddyModelIDs(t, path)
	if !hasModel(got, "gpt-6.3") || hasModel(got, "gpt-6.4-astra") {
		t.Fatalf("connected list %v", got)
	}

	// the same list: nothing to write
	if keepOnce(context.Background()) {
		t.Fatal("an unchanged list counted as changed")
	}

	// X6 adds a model
	mu.Lock()
	ids = append(ids, "gpt-6.4-astra")
	mu.Unlock()
	if !keepOnce(context.Background()) {
		t.Fatal("the new model did not count as a change")
	}
	got = workbuddyModelIDs(t, path)
	if !hasModel(got, "gpt-6.4-astra") || !hasModel(got, "gpt-6.3") || !hasModel(got, "claude-opus-5") {
		t.Fatalf("after the keep round WorkBuddy lists %v", got)
	}

	// X6 unreachable: the saved list and WorkBuddy's stay
	srv.Close()
	if keepOnce(context.Background()) {
		t.Fatal("a failed round counted as a change")
	}
	if got := workbuddyModelIDs(t, path); !hasModel(got, "gpt-6.4-astra") {
		t.Fatalf("a failed round took models away: %v", got)
	}
}

// 更新 by hand writes the connected apps again even when the list is the
// same as before.
func TestRefreshSyncsWired(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	var mu sync.Mutex
	ids := []string{"gpt-6.3"}
	srv := relayModelsServer(t, &ids, &mu)
	synced := 0
	oldSync := SyncWired
	SyncWired = func() { synced++ }
	t.Cleanup(func() { SyncWired = oldSync })
	p, err := provider.FromPreset("x6-relay")
	if err != nil {
		t.Fatal(err)
	}
	p.Key, p.Chat, p.Responses, p.Anthropic = "sk-test", srv.URL+"/v1", srv.URL+"/v1", ""
	if err := provider.Save(p); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 2; i++ {
		r := Refresh(context.Background())
		if r.Saved || r.Models != 1 {
			t.Fatalf("refresh %d: %+v", i, r)
		}
		if synced != i {
			t.Fatalf("refresh %d synced %d times", i, synced)
		}
	}
}
