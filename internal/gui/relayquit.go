//go:build relayonly

package gui

import (
	"log"
	"time"

	"github.com/yetone/magpie/internal/agent"
)

// Relay Launcher's quit and start. The quit records when it put the
// agents back and whether Codex's fast mode was on, then, once Codex is
// disconnected, puts its fast mode back as the Disconnect button does. The
// start's reconnect restarts each desktop app it connects again, as the
// Connect button does, and a CLI only when it was started while the
// launcher was closed (it read the config the quit put back); a CLI
// running since before the quit already calls the gateway and is left
// alone. Codex's fast mode is turned on again once Codex is connected.
func init() {
	quitRestore = func(as []*agent.Agent) ([]string, error) {
		rec := agent.QuitRecord{At: time.Now()}
		var codex *agent.Agent
		for _, a := range as {
			if a.ID == "codex" && a.Path != "" && a.Wired() && !a.Disconnected() {
				codex = a
				rec.CodexFast = agent.CodexFastOn(a.Path)
			}
		}
		if err := agent.SaveQuitRecord(rec); err != nil {
			log.Println("quit record:", err)
		}
		ids, err := agent.RestoreOnQuit(as)
		if codex != nil && hasID(ids, "codex") {
			if e := agent.RestoreCodexFast(codex.Path); e != nil {
				log.Println("codex fast on quit:", e)
			}
		}
		return ids, err
	}
	startRewire = func(all []*agent.Agent) ([]string, error) {
		rec, _ := agent.TakeQuitRecord()
		ids, err := agent.RewireOnStart(all)
		for _, id := range ids {
			for _, a := range all {
				if a.ID != id {
					continue
				}
				if id == "codex" && rec.CodexFast && a.Path != "" {
					if e := agent.SetCodexFast(a.Path, true); e != nil {
						log.Println("codex fast on start:", e)
					}
				}
				relayRestartAtStart(a, rec.At)
				break
			}
		}
		return ids, err
	}
}

func hasID(ids []string, id string) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}
