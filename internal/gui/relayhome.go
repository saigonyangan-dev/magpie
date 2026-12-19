//go:build relayonly

package gui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"runtime"
	"sync"
	"time"

	"github.com/yetone/magpie/internal/agent"
	"github.com/yetone/magpie/internal/relayfiles"
	"github.com/yetone/magpie/internal/relayhome"
	"github.com/yetone/magpie/internal/settings"
)

// relayModelsOnce starts the model list's keep once for the app.
var relayModelsOnce sync.Once

func relayHomeRoutes(mux *http.ServeMux, w Windows) {
	relayUpdateRoutes(mux, w)
	if w != nil {
		// signed in: x6's /v1/models now and every 30 minutes, the
		// connected apps written again when it changes
		relayModelsOnce.Do(func() {
			go relayhome.KeepModels(backendCtx, func() bool { return x6.Status().LoggedIn })
		})
	}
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
		relayRestart(a)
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
		relayRestart(a)
		writeJSON(rw, relayhome.Build(Version, x6.Status()))
	})
	mux.HandleFunc("POST /api/relay/restore-on-quit", func(rw http.ResponseWriter, r *http.Request) {
		var in struct {
			On bool `json:"on"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			fail(rw, err)
			return
		}
		s := settings.Load()
		s.RelayKeepOnQuit = !in.On
		if err := settings.Save(s); err != nil {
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
		if restartsOnDisconnect(id) {
			relayRestart(a)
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
			err := agent.OpenInstalledApp(ctx, id)
			if err != nil && in.ID != "codex-app" && sharedCard(in.ID) && errors.Is(err, agent.ErrAppNotInstalled) {
				// One config (DeepSeek Harness): its card counts the CLI
				// alone as the agent installed, so with no desktop app
				// installed, the CLI opens in a terminal, as relayRestart's.
				// A desktop app that is installed but didn't open (a Store
				// launch, a timeout) is said, not swapped for the CLI.
				if a, ferr := agent.Find(id); ferr == nil && a.BinPath() != "" {
					if run := agentCommand(a); run != "" && agentTerminal(run, a.Name, "") == nil {
						return
					}
				}
			}
			if err != nil {
				fail(rw, err)
			}
			return
		}
		a, err := agent.Find(id)
		if err != nil {
			fail(rw, err)
			return
		}
		if appFirst(in.ID) && a.HasApp() {
			// OpenCode: the desktop app first where one is installed
			// (only it, or it beside the CLI); the CLI in a terminal only
			// when no desktop app is here. One button, one clear rule:
			// both read the same config, so either is the agent connected.
			err := agent.OpenInstalledApp(ctx, id)
			if err == nil || !errors.Is(err, agent.ErrAppNotInstalled) {
				if err != nil {
					fail(rw, err)
				}
				return
			}
		}
		run := agentCommand(a)
		if run == "" && sharedCard(in.ID) && a.HasApp() {
			// One config, no CLI here (Kimi Code, Hermes Agent, Droid): the
			// card counts the desktop app alone as the agent installed
			// (relayhome's cardFor), so 打开 opens that app, found by the
			// same lookup (HasApp, OpenInstalledApp)
			if err := agent.OpenInstalledApp(ctx, id); err != nil {
				fail(rw, err)
			}
			return
		}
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

// sharedCard says the card id is one config for the desktop app and the
// CLI (relayhome.Spec.Shared).
func sharedCard(id string) bool {
	for _, s := range relayhome.Specs() {
		if s.ID == id {
			return s.Shared
		}
	}
	return false
}

// appFirst says a CLI card opens its agent's desktop app when one is
// installed, before the CLI: OpenCode, whose CLI and desktop apps read one
// config (relayhome's Variant).
func appFirst(id string) bool { return id == "opencode" }

// restartsOnDisconnect says Disconnect ends the agent's running copies
// and opens again what was open, as Connect does: OpenCode's desktop app,
// TUI and the background service both share keep the config they read at
// start (agent.forceSpecs), so without it they went on calling the
// launcher's gateway after Disconnect put the user's config back.
func restartsOnDisconnect(id string) bool { return id == "opencode" }

func kindOf(id string) string {
	for _, s := range relayhome.Specs() {
		if s.ID == id {
			return s.Kind
		}
	}
	return ""
}

// relayRestart ends the agent's running copies right after Connect or
// Reconnect, as the product owner asked (2026-12-10): a copy already
// running read its config at start and keeps its old endpoint. The desktop
// app opens again by itself; a CLI that was running gets a new terminal.
func relayRestart(a *agent.Agent) {
	relayRestartWith(a, agent.ForceRestart)
}

// relayRestartAtStart is the start's restart after a quit put the agents
// back (agent.ForceRestartAtStart): the desktop app as relayRestart does,
// a CLI only when it was started after the quit.
func relayRestartAtStart(a *agent.Agent, quitAt time.Time) {
	relayRestartWith(a, func(ctx context.Context, id string) agent.Restarted {
		return agent.ForceRestartAtStart(ctx, id, quitAt)
	})
}

// restarting holds the agents a restart is under way for, so the start's
// restart and a Reconnect clicked meanwhile don't both end and open one.
var restarting sync.Map

func relayRestartWith(a *agent.Agent, restart func(context.Context, string) agent.Restarted) {
	if _, busy := restarting.LoadOrStore(a.ID, true); busy {
		log.Printf("relay: restart of %s already under way", a.ID)
		return
	}
	go func() {
		defer restarting.Delete(a.ID)
		ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
		defer cancel()
		r := restart(ctx, a.ID)
		if r.Ended > 0 {
			log.Printf("relay: restarted %s: ended %d, app %v, cli %v %s", a.ID, r.Ended, r.App, r.CLI, r.Err)
		}
		if r.CLI {
			if run := agentCommand(a); run != "" {
				_ = agentTerminal(inDir(run, r.Dir, runtime.GOOS), a.Name, "")
			}
		}
	}()
}

// inDir has the shell line run start in folder dir, the one the CLI that
// was ended ran in, on macOS and Linux; on Windows, or with no dir, run is
// as it is (the terminal opens at home).
func inDir(run, dir, goos string) string {
	if dir == "" || goos == "windows" {
		return run
	}
	return "cd " + shellQuote(dir) + " && " + run
}
