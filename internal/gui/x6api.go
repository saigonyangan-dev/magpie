package gui

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"runtime"
	"time"

	"github.com/yetone/magpie/internal/proc"
	"github.com/yetone/magpie/internal/x6harness"
)

// loginOS and loginBrowser are runtime.GOOS and proc.OpenBrowser; tests
// stand in for them.
var (
	loginOS      = runtime.GOOS
	loginBrowser = proc.OpenBrowser
)

// openLogin hands the X6 authorize page to the system browser. On Windows
// proc.OpenBrowser comes first: it starts rundll32 url.dll by its full
// path in System32, where Wails' Browser.OpenURL could answer success with
// no browser started (a sign-in after a logout waited on a page that never
// opened). Wails is the fallback there; elsewhere it stays first.
func openLogin(w Windows, raw string) error {
	if loginOS == "windows" {
		err := loginBrowser(raw)
		if err == nil {
			return nil
		}
		if w == nil {
			return err
		}
		return w.OpenURL(raw)
	}
	if w == nil {
		return errors.New("no browser")
	}
	return w.OpenURL(raw)
}

// x6 is this install's X6 harness session.
var x6 = &x6harness.App{}

func harnessRoutes(mux *http.ServeMux, w Windows) {
	go x6.Resume()
	mux.HandleFunc("GET /api/x6/session", func(rw http.ResponseWriter, r *http.Request) {
		writeJSON(rw, x6.Status())
	})
	mux.HandleFunc("POST /api/x6/login", func(rw http.ResponseWriter, r *http.Request) {
		var body struct {
			Line   string `json:"line"`
			Locale string `json:"locale"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body.Line == "" {
			body.Line = "cn"
		}
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
		defer cancel()
		st, err := x6.Login(ctx, body.Line, x6harness.DeviceName(), body.Locale, func(raw string) error {
			return openLogin(w, raw)
		})
		if err != nil {
			code := ""
			var he *x6harness.Error
			if errors.As(err, &he) {
				code = he.Code
			}
			if errors.Is(err, x6harness.ErrLoginCancelled) {
				code = "cancelled"
			}
			rw.Header().Set("Content-Type", "application/json")
			rw.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(rw).Encode(map[string]string{"error": err.Error(), "code": code})
			return
		}
		writeJSON(rw, st)
	})
	// 取消: the login waiting for its browser stops, and Login can be
	// pressed again as this answers
	mux.HandleFunc("POST /api/x6/login/cancel", func(rw http.ResponseWriter, r *http.Request) {
		x6.CancelLogin()
		writeJSON(rw, x6.Status())
	})
	mux.HandleFunc("POST /api/x6/logout", func(rw http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
		defer cancel()
		if err := x6.Logout(ctx); err != nil {
			fail(rw, err)
			return
		}
		writeJSON(rw, x6.Status())
	})
}
