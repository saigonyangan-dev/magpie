package gui

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/yetone/magpie/internal/x6harness"
)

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
			if w == nil {
				return errors.New("no browser")
			}
			return w.OpenURL(raw)
		})
		if err != nil {
			code := ""
			var he *x6harness.Error
			if errors.As(err, &he) {
				code = he.Code
			}
			rw.Header().Set("Content-Type", "application/json")
			rw.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(rw).Encode(map[string]string{"error": err.Error(), "code": code})
			return
		}
		writeJSON(rw, st)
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
