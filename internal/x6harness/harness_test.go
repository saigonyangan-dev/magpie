package x6harness

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestPKCEIsS256(t *testing.T) {
	v, err := NewVerifier()
	if err != nil {
		t.Fatal(err)
	}
	if err := checkVerifier(v); err != nil {
		t.Fatal(err)
	}
	ch, err := ChallengeS256(v)
	if err != nil || len(ch) < 43 {
		t.Fatal(ch, err)
	}
	if _, err := ChallengeS256("short"); err == nil {
		t.Fatal("short verifier accepted")
	}
	if _, err := ChallengeS256(v + "+"); err == nil {
		t.Fatal("verifier with + accepted")
	}
}

func TestStateMustMatch(t *testing.T) {
	s, err := NewState()
	if err != nil || !StateOK(s, s) {
		t.Fatal(s, err)
	}
	if StateOK(s, s+"x") || StateOK("", s) || StateOK("abc", "abd") {
		t.Fatal("mismatched state accepted")
	}
}

func TestRedirectLoopback(t *testing.T) {
	ok := []string{
		"http://127.0.0.1:54321/x6/oauth/callback",
		"http://[::1]:8080/oauth/callback",
		"http://127.0.0.1:1/cb",
	}
	bad := []string{
		"http://localhost:8765/cb",
		"http://127.0.0.1:8765/cb?x=1",
		"https://127.0.0.1:1/cb",
		"http://127.0.0.1:1/",
		"http://127.0.0.1:1",
		"http://user@127.0.0.1:1/cb",
		"http://8.8.8.8:1/cb",
	}
	for _, u := range ok {
		if err := CheckRedirect(u); err != nil {
			t.Errorf("%s: %v", u, err)
		}
	}
	for _, u := range bad {
		if err := CheckRedirect(u); err == nil {
			t.Errorf("%s accepted", u)
		}
	}
}

func TestErrorActions(t *testing.T) {
	cases := map[string]Action{
		"harness.invalid_redirect_uri":      ActionFixRedirect,
		"harness.pkce_mismatch":             ActionFixPKCE,
		"harness.authorize_request_expired": ActionReauthorize,
		"harness.code_invalid":              ActionReauthorize,
		"harness.invalid_input":             ActionBadInput,
		"harness.session_revoked":           ActionLogin,
		"common.unauthenticated":            ActionRefresh,
		"common.too_many_requests":          ActionBackoff,
		"common.upstream_unavailable":       ActionRetry,
		"tenant.no_project_available":       ActionNoProject,
		"tenant.permission_denied":          ActionShow,
	}
	for code, want := range cases {
		if got := Handle(code); got != want {
			t.Errorf("%s -> %s, want %s", code, got, want)
		}
	}
}

func TestLinesStayPaired(t *testing.T) {
	if !strings.HasSuffix(CN.Harness, "x6.ai") || !strings.HasSuffix(CN.Console, "x6.ai") || !strings.HasSuffix(CN.Data, "x6.ai") {
		t.Fatal(CN)
	}
	if !strings.Contains(Global.Harness, "x6pro.io") || !strings.Contains(Global.Console, "x6pro.io") || !strings.Contains(Global.Data, "x6pro.io") {
		t.Fatal(Global)
	}
	if CN.OpenAIBase() != "https://api.x6.ai/v1" || Global.OpenAIBase() != "https://api.x6pro.io/v1" {
		t.Fatal(CN.OpenAIBase(), Global.OpenAIBase())
	}
}

// redirectOpen answers a login's authorize step the way the browser does:
// it takes the callback with the state Begin chose.
func redirectOpen(t *testing.T) func(raw string) error {
	t.Helper()
	return func(raw string) error {
		u, err := url.Parse(raw)
		if err != nil {
			return err
		}
		if u.Query().Get("code_challenge_method") != "S256" {
			t.Fatal(u.RawQuery)
		}
		red := u.Query().Get("redirect_uri")
		if err := CheckRedirect(red); err != nil {
			t.Fatal(err)
		}
		cb, _ := url.Parse(red)
		q := cb.Query()
		q.Set("code", "once")
		q.Set("state", u.Query().Get("state"))
		cb.RawQuery = q.Encode()
		res, err := http.Get(cb.String())
		if err != nil {
			return err
		}
		io.Copy(io.Discard, res.Body)
		res.Body.Close()
		return nil
	}
}

// Login answers once the device key is saved; a model list that takes long
// settles behind it, and the page's connect waits on Status' busy.
func TestLoginAnswersBeforeTheModelList(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	mux := http.NewServeMux()
	mux.HandleFunc("POST /harness/v1/auth/token", func(w http.ResponseWriter, r *http.Request) {
		writeOK(w, Tokens{AccessToken: "access", RefreshToken: "refresh-1", ExpiresIn: 900, TokenType: "Bearer"})
	})
	mux.HandleFunc("POST /harness/v1/devices/credential", func(w http.ResponseWriter, r *http.Request) {
		writeOK(w, Credential{Created: true, Secret: "sk-test-secret", KeyPrefix: "sk-test"})
	})
	mux.HandleFunc("GET /harness/v1/wallet", func(w http.ResponseWriter, r *http.Request) {
		writeOK(w, Wallet{Name: "Default", AvailableBalance: "9.00", Currency: "USD"})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	line := Line{ID: "cn", Harness: srv.URL, Data: "https://api.x6.ai", Console: "https://console.x6.ai"}

	oldApply, oldUnwire := ApplyKey, Unwire
	ApplyKey = func(Line, string) (int, error) {
		close(started)
		<-release
		return 5, nil
	}
	Unwire = func() error { return nil }
	t.Cleanup(func() { ApplyKey, Unwire = oldApply, oldUnwire })

	dir := t.TempDir()
	app := &App{Dir: dir, Client: &Client{HTTP: srv.Client()}, Resolve: func(id string) (Line, error) {
		if id != "cn" {
			t.Errorf("line %s", id)
		}
		return line, nil
	}}
	defer app.Stop()

	began := time.Now()
	st, err := app.Login(context.Background(), "cn", "Relay Launcher test", "en-US", redirectOpen(t))
	if err != nil {
		t.Fatal(err)
	}
	if took := time.Since(began); took > 2*time.Second {
		t.Fatalf("Login waited %s on the model list", took)
	}
	if !st.LoggedIn || !st.Busy {
		t.Fatalf("answer %+v", st)
	}
	if s, err := Load(dir); err != nil || s.APIKey != "sk-test-secret" {
		t.Fatalf("the key is not saved when the answer is: %+v %v", s, err)
	}

	<-started
	close(release)
	deadline := time.Now().Add(5 * time.Second)
	for {
		sts := app.Status()
		if !sts.Busy && sts.Models == 5 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("settle did not finish: %+v", sts)
		}
		time.Sleep(10 * time.Millisecond)
	}
	if s, err := Load(dir); err != nil || s.Balance != "9.00" {
		t.Fatalf("wallet not kept: %+v %v", s, err)
	}
	if sts := app.Status(); sts.Balance != "9.00" {
		t.Fatalf("status %+v", sts)
	}
}

// A settle left behind by a logout or a newer login stops at its gen check
// and leaves the newer login's busy alone.
func TestStaleSettleKeepsBusy(t *testing.T) {
	dir := t.TempDir()
	if err := Write(dir, Saved{DeviceID: "d", Line: "cn", APIKey: "sk"}); err != nil {
		t.Fatal(err)
	}
	app := &App{Dir: dir}
	app.mu.Lock()
	app.gen = 2
	app.busy = true
	app.mu.Unlock()
	app.settle(1, Line{}, "old-key", "access")
	if st := app.Status(); !st.Busy {
		t.Fatal("a stale settle cleared the newer login's busy")
	}
}

func TestLoginSavesSecretOnce(t *testing.T) {
	var gotVerifier string
	mux := http.NewServeMux()
	mux.HandleFunc("POST /harness/v1/auth/token", func(w http.ResponseWriter, r *http.Request) {
		var m map[string]string
		json.NewDecoder(r.Body).Decode(&m)
		gotVerifier = m["code_verifier"]
		if m["code"] != "once" || m["redirect_uri"] == "" || strings.Contains(m["redirect_uri"], "localhost") {
			writeErr(w, 400, "harness.code_invalid", "bad")
			return
		}
		writeOK(w, Tokens{AccessToken: "access", RefreshToken: "refresh-1", ExpiresIn: 900, TokenType: "Bearer"})
	})
	issued := false
	mux.HandleFunc("POST /harness/v1/devices/credential", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer access" {
			writeErr(w, 401, "common.unauthenticated", "no")
			return
		}
		var m map[string]string
		json.NewDecoder(r.Body).Decode(&m)
		if len(m["device_id"]) < 32 {
			writeErr(w, 400, "harness.invalid_input", "id")
			return
		}
		if !issued {
			issued = true
			writeOK(w, Credential{Created: true, Secret: "sk-test-secret", KeyPrefix: "sk-test"})
			return
		}
		writeOK(w, Credential{Created: false})
	})
	mux.HandleFunc("GET /harness/v1/wallet", func(w http.ResponseWriter, r *http.Request) {
		writeOK(w, Wallet{Name: "Default", AvailableBalance: "12.34", Currency: "USD", PointsRemaining: "70"})
	})
	mux.HandleFunc("POST /harness/v1/auth/refresh", func(w http.ResponseWriter, r *http.Request) {
		writeOK(w, Tokens{AccessToken: "access-2", RefreshToken: "refresh-2", ExpiresIn: 900})
	})
	mux.HandleFunc("POST /harness/v1/auth/logout", func(w http.ResponseWriter, r *http.Request) {
		writeOK(w, map[string]any{})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	line := Line{ID: "cn", Harness: srv.URL, Data: "https://api.x6.ai", Console: "https://console.x6.ai"}

	dir := t.TempDir()
	oldApply, oldUnwire := ApplyKey, Unwire
	ApplyKey = func(Line, string) (int, error) { return 3, nil }
	unwired := 0
	Unwire = func() error { unwired++; return nil }
	t.Cleanup(func() { ApplyKey, Unwire = oldApply, oldUnwire })

	app := &App{Dir: dir, Client: &Client{HTTP: srv.Client()}, Resolve: func(id string) (Line, error) {
		if id != "cn" {
			t.Errorf("line %s", id)
		}
		return line, nil
	}}
	defer app.Stop()

	st, err := app.Login(context.Background(), "cn", "Relay Launcher test", "en-US", redirectOpen(t))
	if err != nil {
		t.Fatal(err)
	}
	if !st.LoggedIn {
		t.Fatalf("%+v", st)
	}
	// the model list and the wallet land behind the answer (settle): wait
	// for both before reading the files below
	settled := time.Now().Add(5 * time.Second)
	for {
		saved, lerr := Load(dir)
		sts := app.Status()
		if lerr == nil && sts.Models == 3 && saved.Balance == "12.34" && saved.Points == "70" {
			break
		}
		if time.Now().After(settled) {
			t.Fatalf("login did not settle: %+v %+v %v", sts, saved, lerr)
		}
		time.Sleep(10 * time.Millisecond)
	}
	saved, err := Load(dir)
	if err != nil || saved.APIKey != "sk-test-secret" || saved.RefreshToken != "refresh-1" || saved.DeviceID == "" || saved.Balance != "12.34" || saved.Currency != "USD" {
		t.Fatalf("%+v %v", saved, err)
	}
	// Windows has ACLs, not modes: its Stat reports 0666 for a 0600 file.
	if runtime.GOOS != "windows" {
		info, err := os.Stat(dir + "/" + File)
		if err != nil || info.Mode().Perm() != 0o600 {
			t.Fatal(info.Mode(), err)
		}
	}
	if gotVerifier == "" {
		t.Fatal("verifier was not sent")
	}
	first := saved.DeviceID

	// a second credential call does not replace a saved secret with empty
	again, err := app.client().Credential(context.Background(), line, "access", first, "Relay Launcher test")
	if err != nil || again.Created || again.Secret != "" {
		t.Fatal(again, err)
	}
	saved, _ = Load(dir)
	if saved.APIKey != "sk-test-secret" || saved.DeviceID != first {
		t.Fatal("device id or secret changed")
	}

	tok, err := app.client().Refresh(context.Background(), line, saved.RefreshToken)
	if err != nil || tok.RefreshToken != "refresh-2" {
		t.Fatal(tok, err)
	}
	if err := app.Logout(context.Background()); err != nil {
		t.Fatal(err)
	}
	if unwired != 1 {
		t.Fatalf("logout unwired %d times", unwired)
	}
	saved, _ = Load(dir)
	if saved.APIKey != "" || saved.RefreshToken != "" || saved.DeviceID != first {
		t.Fatalf("after logout %+v", saved)
	}
}

func TestSavedBalanceSurvivesRestart(t *testing.T) {
	dir := t.TempDir()
	err := Write(dir, Saved{
		DeviceID: "d", Line: "cn", APIKey: "sk", OrgName: "默认组织",
		Balance: "38.960438", Currency: "USD", Points: "9",
	})
	if err != nil {
		t.Fatal(err)
	}
	st := (&App{Dir: dir}).Status()
	if !st.LoggedIn || st.Org != "默认组织" || st.Balance != "38.960438" || st.Currency != "USD" || st.Points != "9" {
		t.Fatalf("%+v", st)
	}
	cleared, err := ClearSecrets(dir)
	if err != nil || cleared.Balance != "" || cleared.Currency != "" || cleared.OrgName != "" || cleared.DeviceID != "d" {
		t.Fatalf("%+v %v", cleared, err)
	}
}

func TestRevokedRefreshKeepsBalance(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /harness/v1/auth/refresh", func(w http.ResponseWriter, r *http.Request) {
		writeErr(w, 401, "harness.session_revoked", "revoked")
	})
	hits := 0
	mux.HandleFunc("GET /harness/v1/wallet", func(w http.ResponseWriter, r *http.Request) {
		hits++
		writeOK(w, Wallet{AvailableBalance: "0", Currency: "USD"})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	dir := t.TempDir()
	if err := Write(dir, Saved{
		DeviceID: "dddddddddddddddddddddddddddddddd", Line: "cn", APIKey: "sk",
		RefreshToken: "rt", OrgName: "默认组织", Balance: "38.960438", Currency: "USD",
	}); err != nil {
		t.Fatal(err)
	}
	app := &App{Dir: dir, Client: &Client{HTTP: srv.Client()}, Resolve: func(id string) (Line, error) {
		return Line{ID: "cn", Harness: srv.URL}, nil
	}}
	if err := app.pollOnce(); err != nil {
		t.Fatal(err)
	}
	if hits != 0 {
		t.Fatalf("wallet was called %d times", hits)
	}
	st := app.Status()
	if !st.NeedsLogin || st.Balance != "38.960438" || st.Currency != "USD" || st.Org != "默认组织" {
		t.Fatalf("%+v", st)
	}
	saved, err := Load(dir)
	if err != nil || saved.Balance != "38.960438" {
		t.Fatalf("%+v %v", saved, err)
	}
}

func TestNumericBalanceStillLoads(t *testing.T) {
	dir := t.TempDir()
	raw := []byte(`{"device_id":"d","line":"cn","api_key":"sk","org_name":"默认组织","balance":38.960438,"currency":"USD","points":70}`)
	if err := os.WriteFile(dir+"/"+File, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	saved, err := Load(dir)
	if err != nil || saved.OrgName != "默认组织" || saved.Balance != "38.960438" || saved.Currency != "USD" || saved.Points != "70" {
		t.Fatalf("%+v %v", saved, err)
	}
	st := (&App{Dir: dir}).Status()
	if !st.LoggedIn || st.Org != "默认组织" || st.Balance != "38.960438" || st.Currency != "USD" || st.Points != "70" {
		t.Fatalf("%+v", st)
	}
}

func TestNumericWalletIsSaved(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /harness/v1/auth/refresh", func(w http.ResponseWriter, r *http.Request) {
		writeOK(w, Tokens{AccessToken: "access", RefreshToken: "rt2", ExpiresIn: 900})
	})
	mux.HandleFunc("GET /harness/v1/wallet", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"code":"ok","data":{"name":"默认组织","available_balance":38.960438,"currency":"USD","points_remaining":70}}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	dir := t.TempDir()
	if err := Write(dir, Saved{DeviceID: "dddddddddddddddddddddddddddddddd", Line: "cn", APIKey: "sk", RefreshToken: "rt", OrgName: "默认组织"}); err != nil {
		t.Fatal(err)
	}
	app := &App{Dir: dir, Client: &Client{HTTP: srv.Client()}, Resolve: func(id string) (Line, error) {
		return Line{ID: "cn", Harness: srv.URL}, nil
	}}
	if err := app.pollOnce(); err != nil {
		t.Fatal(err)
	}
	st := app.Status()
	if st.NeedsLogin || st.Balance != "38.960438" || st.Currency != "USD" || st.Points != "70" || st.Org != "默认组织" {
		t.Fatalf("%+v", st)
	}
}

func TestRefreshRevokedNeedsLogin(t *testing.T) {
	err := &Error{Code: "harness.session_revoked", HTTP: 401}
	if err.Action() != ActionLogin {
		t.Fatal(err.Action())
	}
	_ = time.Second
}

func writeOK(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"code": "ok", "data": data, "timestamp": 1})
}

func writeErr(w http.ResponseWriter, status int, code, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]any{"code": code, "message": msg, "data": nil, "timestamp": 1})
}

// The device key's secret is handed out once. An install that lost its key
// (a logout, an older build) can never get it back for that device, so the
// login registers a new device and takes that key.
func TestLoginTakesANewDeviceWhenTheKeyIsGone(t *testing.T) {
	const oldDevice = "11111111-2222-4333-8444-555555555555"
	mux := http.NewServeMux()
	mux.HandleFunc("POST /harness/v1/auth/token", func(w http.ResponseWriter, r *http.Request) {
		writeOK(w, Tokens{AccessToken: "access", RefreshToken: "refresh-1", ExpiresIn: 900, TokenType: "Bearer"})
	})
	var asked []string
	mux.HandleFunc("POST /harness/v1/devices/credential", func(w http.ResponseWriter, r *http.Request) {
		var m map[string]string
		json.NewDecoder(r.Body).Decode(&m)
		asked = append(asked, m["device_id"])
		if m["device_id"] == oldDevice {
			writeOK(w, Credential{Created: false, KeyPrefix: "sk-old", APIKeyID: "id-old"})
			return
		}
		writeOK(w, Credential{Created: true, Secret: "sk-new-secret", KeyPrefix: "sk-new"})
	})
	mux.HandleFunc("GET /harness/v1/wallet", func(w http.ResponseWriter, r *http.Request) {
		writeOK(w, Wallet{Name: "Default", AvailableBalance: "1.00", Currency: "USD"})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	line := Line{ID: "cn", Harness: srv.URL, Data: "https://api.x6.ai", Console: "https://console.x6.ai"}

	oldApply, oldUnwire := ApplyKey, Unwire
	ApplyKey = func(Line, string) (int, error) { return 2, nil }
	Unwire = func() error { return nil }
	t.Cleanup(func() { ApplyKey, Unwire = oldApply, oldUnwire })

	dir := t.TempDir()
	if err := Write(dir, Saved{DeviceID: oldDevice, Line: "cn"}); err != nil {
		t.Fatal(err)
	}
	app := &App{Dir: dir, Client: &Client{HTTP: srv.Client()}, Resolve: func(id string) (Line, error) {
		return line, nil
	}}
	defer app.Stop()

	st, err := app.Login(context.Background(), "cn", "Relay Launcher test", "en-US", redirectOpen(t))
	if err != nil {
		t.Fatal(err)
	}
	if !st.LoggedIn {
		t.Fatalf("%+v", st)
	}
	saved, err := Load(dir)
	if err != nil || saved.APIKey != "sk-new-secret" || saved.DeviceID == "" || saved.DeviceID == oldDevice {
		t.Fatalf("%+v %v", saved, err)
	}
	if len(asked) != 2 || asked[0] != oldDevice || asked[1] == oldDevice {
		t.Fatalf("credential calls %v", asked)
	}
}
