//go:build relayonly

package gui

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/yetone/magpie/internal/agent"
	"github.com/yetone/magpie/internal/relayfiles"
	"github.com/yetone/magpie/internal/relayhome"
)

func relayHomeRoutes(mux *http.ServeMux, w Windows) {
	relayUpdateRoutes(mux, w)
	mux.HandleFunc("GET /api/relay/home", func(rw http.ResponseWriter, r *http.Request) {
		writeJSON(rw, relayhome.Build(Version, x6.Status()))
	})
	mux.HandleFunc("POST /api/relay/connect", func(rw http.ResponseWriter, r *http.Request) {
		id, ok := relayAgent(rw, r)
		if !ok {
			return
		}
		a, err := agent.Find(id)
		if err != nil {
			fail(rw, err)
			return
		}
		fresh, err := relayfiles.Begin(id, relayfiles.Paths(id, a.Path))
		if err != nil {
			fail(rw, err)
			return
		}
		if _, err = a.ConnectHow(); err != nil {
			_ = relayfiles.Abort(id)
			fail(rw, err)
			return
		}
		if fresh {
			if err := relayfiles.Seal(id); err != nil {
				fail(rw, err)
				return
			}
		}
		writeJSON(rw, relayhome.Build(Version, x6.Status()))
	})
	mux.HandleFunc("POST /api/relay/reapply", func(rw http.ResponseWriter, r *http.Request) {
		id, ok := relayAgent(rw, r)
		if !ok {
			return
		}
		a, err := agent.Find(id)
		if err != nil {
			fail(rw, err)
			return
		}
		if err := a.Reapply(); err != nil {
			fail(rw, err)
			return
		}
		writeJSON(rw, relayhome.Build(Version, x6.Status()))
	})
	mux.HandleFunc("POST /api/relay/disconnect", func(rw http.ResponseWriter, r *http.Request) {
		id, ok := relayAgent(rw, r)
		if !ok {
			return
		}
		a, err := agent.Find(id)
		if err != nil {
			fail(rw, err)
			return
		}
		if _, err := relayfiles.Restore(id); err != nil {
			fail(rw, err)
			return
		}
		if id == "codex" && a.Path != "" {
			if err := agent.RestoreCodexFast(a.Path); err != nil {
				fail(rw, err)
				return
			}
		}
		if err := a.Disconnect(); err != nil {
			fail(rw, err)
			return
		}
		writeJSON(rw, relayhome.Build(Version, x6.Status()))
	})
	mux.HandleFunc("POST /api/relay/pick", func(rw http.ResponseWriter, r *http.Request) {
		var in struct {
			ID    string `json:"id"`
			Field string `json:"field"`
			Value string `json:"value"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			fail(rw, err)
			return
		}
		id := relayhomeAgent(in.ID)
		a, err := agent.Find(id)
		if err != nil {
			fail(rw, err)
			return
		}
		if in.Field != "model" && in.Field != "effort" {
			http.Error(rw, "unknown field", http.StatusBadRequest)
			return
		}
		if err := a.Pick(in.Field, in.Value); err != nil {
			fail(rw, err)
			return
		}
		writeJSON(rw, relayhome.Build(Version, x6.Status()))
	})
	mux.HandleFunc("POST /api/relay/fast", func(rw http.ResponseWriter, r *http.Request) {
		var in struct {
			On bool `json:"on"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			fail(rw, err)
			return
		}
		a, err := agent.Find("codex")
		if err != nil {
			fail(rw, err)
			return
		}
		if err := agent.SetCodexFast(a.Path, in.On); err != nil {
			fail(rw, err)
			return
		}
		writeJSON(rw, relayhome.Build(Version, x6.Status()))
	})
	mux.HandleFunc("POST /api/relay/refresh", func(rw http.ResponseWriter, r *http.Request) {
		writeJSON(rw, relayhome.Refresh(r.Context()))
	})
	mux.HandleFunc("POST /api/relay/rules", func(rw http.ResponseWriter, r *http.Request) {
		writeJSON(rw, relayhome.RefreshRules(r.Context()))
	})
	mux.HandleFunc("POST /api/relay/open", func(rw http.ResponseWriter, r *http.Request) {
		var in struct {
			ID   string `json:"id"`
			Link string `json:"link"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			fail(rw, err)
			return
		}
		if in.Link != "" {
			if w == nil {
				fail(rw, fmt.Errorf("opening a link is only for the desktop app"))
				return
			}
			if err := w.OpenURL(in.Link); err != nil {
				fail(rw, err)
			}
			return
		}
		id := relayhomeAgent(in.ID)
		ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
		defer cancel()
		if in.ID == "codex-app" || (in.ID != "codex" && kindOf(in.ID) == "app") {
			if err := agent.OpenInstalledApp(ctx, id); err != nil {
				fail(rw, err)
			}
			return
		}
		a, err := agent.Find(id)
		if err != nil {
			fail(rw, err)
			return
		}
		run := agentCommand(a)
		if run == "" {
			name := a.Name
			for _, s := range relayhome.Specs() {
				if s.ID == in.ID {
					name = s.Name
				}
			}
			fail(rw, relayhome.ErrNoCommand(name, a.Bin))
			return
		}
		if err := agentTerminal(run, a.Name, ""); err != nil {
			fail(rw, err)
		}
	})
}

func relayAgent(rw http.ResponseWriter, r *http.Request) (string, bool) {
	var in struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		fail(rw, err)
		return "", false
	}
	return relayhomeAgent(in.ID), true
}

func relayhomeAgent(id string) string {
	for _, s := range relayhome.Specs() {
		if s.ID == id {
			return relayhome.AgentID(s)
		}
	}
	return id
}

func kindOf(id string) string {
	for _, s := range relayhome.Specs() {
		if s.ID == id {
			return s.Kind
		}
	}
	return ""
}
