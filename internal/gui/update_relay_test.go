//go:build relayonly

package gui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestRelayUpdateStaysOff: a relay build does not ask upstream magpie's
// feed. Accepting that update would replace the program with stock magpie.
func TestRelayUpdateStaysOff(t *testing.T) {
	if !updatesOff() {
		t.Fatal("relay build still updates")
	}
	h := Handler(nil, nil)
	for _, req := range []*http.Request{
		httptest.NewRequest(http.MethodGet, "/api/update?fresh=1", nil),
		httptest.NewRequest(http.MethodPost, "/api/update/check", strings.NewReader("{}")),
		httptest.NewRequest(http.MethodPost, "/api/update/install", strings.NewReader("{}")),
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != 200 {
			t.Fatalf("%s %s: %d %s", req.Method, req.URL.Path, rec.Code, rec.Body.String())
		}
		var j updateJSON
		if err := json.Unmarshal(rec.Body.Bytes(), &j); err != nil {
			t.Fatal(err)
		}
		if j.State != "fixed" || j.Latest != "" || j.Current == "" {
			t.Fatalf("%s %s: %+v", req.Method, req.URL.Path, j)
		}
	}
	if updates.install(false) {
		t.Fatal("install replaced the program")
	}
}
