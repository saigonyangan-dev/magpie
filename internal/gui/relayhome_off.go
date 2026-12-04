//go:build !relayonly

package gui

import "net/http"

func relayHomeRoutes(mux *http.ServeMux, w Windows) {}
