//go:build relayonly

package gui

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/yetone/magpie/internal/relayupdate"
	"github.com/yetone/magpie/internal/settings"
)

// relayUpdater checks Relay Launcher's own signed manifest (relayupdate)
// shortly after start and every six hours, and installs on the user's
// click. Upstream magpie's updater stays off (updatesOff).
var (
	relayUpdater     *relayupdate.Updater
	relayUpdaterOnce sync.Once
	relayNotified    string
	relayNotifiedMu  sync.Mutex
)

func relayUpdateRoutes(mux *http.ServeMux, w Windows) {
	relayUpdaterOnce.Do(func() {
		relayUpdater = &relayupdate.Updater{Current: Version}
		if w != nil {
			relayUpdater.Quit = w.Quit
			relayUpdater.Start()
			go relayUpdateWatch()
		}
	})
	if w != nil && relayUpdater.Quit == nil {
		relayUpdater.Quit = w.Quit
	}
	mux.HandleFunc("GET /api/relay/update", func(rw http.ResponseWriter, r *http.Request) {
		writeJSON(rw, relayUpdater.Snapshot())
	})
	mux.HandleFunc("POST /api/relay/update/check", func(rw http.ResponseWriter, r *http.Request) {
		writeJSON(rw, relayUpdater.Check(r.Context()))
	})
	mux.HandleFunc("POST /api/relay/update/install", func(rw http.ResponseWriter, r *http.Request) {
		writeJSON(rw, relayUpdater.Install())
	})
}

// relayUpdateWatch sends one system notification per new version found.
func relayUpdateWatch() {
	for {
		time.Sleep(30 * time.Second)
		s := relayUpdater.Snapshot()
		if s.State != "available" || s.Latest == "" {
			continue
		}
		relayNotifiedMu.Lock()
		seen := relayNotified == s.Latest
		relayNotified = s.Latest
		relayNotifiedMu.Unlock()
		if seen || relayUpdateNotify == nil {
			continue
		}
		title, body := relayUpdateText(trayLang(settings.Shared().Lang, systemLang), s.Latest)
		relayUpdateNotify(title, body)
	}
}

func relayUpdateText(lang, latest string) (string, string) {
	switch {
	case lang == "zh-TW" || strings.HasPrefix(lang, "zh-Hant"):
		return "Relay Launcher 有新版本", "v" + latest + " 已發佈。打開視窗，點「升級並重新啟動」即可更新。"
	case strings.HasPrefix(lang, "zh"):
		return "Relay Launcher 有新版本", "v" + latest + " 已发布。打开窗口，点「升级并重启」即可更新。"
	}
	return "Relay Launcher update", "v" + latest + " is out. Open the window and click Update and restart."
}
