package x6harness

import (
	"context"
	"errors"
	"net/url"
	"sync"
	"testing"
	"time"
)

// waitFor polls until ok or fails after two seconds.
func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// A login whose browser never came back is cancelled: busy clears, the
// session no longer waits, and Login can be pressed again at once. While
// it waits, Status carries the authorize page, and a second Login opens
// that same page again instead of failing.
func TestCancelLoginFreesBusyAndShowsURL(t *testing.T) {
	line := Line{ID: "cn", Harness: "http://127.0.0.1:1", Data: "https://api.x6.ai", Console: "https://console.x6.ai"}
	dir := t.TempDir()
	app := &App{Dir: dir, Resolve: func(string) (Line, error) { return line, nil }}
	defer app.Stop()

	var mu sync.Mutex
	var opened []string
	open := func(raw string) error {
		mu.Lock()
		opened = append(opened, raw)
		mu.Unlock()
		return nil // the system says yes; no browser comes back
	}
	type result struct {
		st  Status
		err error
	}
	first := make(chan result, 1)
	go func() {
		st, err := app.Login(context.Background(), "cn", "Relay Launcher test", "en-US", open)
		first <- result{st, err}
	}()
	waitFor(t, "the login to wait", func() bool { return app.Status().LoginURL != "" })
	st := app.Status()
	if !st.Busy || st.LoginURL == "" {
		t.Fatalf("waiting status %+v", st)
	}
	u, err := url.Parse(st.LoginURL)
	if err != nil || u.Query().Get("code_challenge_method") != "S256" {
		t.Fatalf("login url %q: %v", st.LoginURL, err)
	}

	// pressed again while it waits: the same page, no error
	again, err := app.Login(context.Background(), "cn", "Relay Launcher test", "en-US", open)
	if err != nil {
		t.Fatalf("second login: %v", err)
	}
	if !again.Waiting || again.LoginURL != st.LoginURL {
		t.Fatalf("second login status %+v", again)
	}
	mu.Lock()
	if len(opened) != 2 || opened[0] != opened[1] {
		t.Fatalf("opened %v", opened)
	}
	mu.Unlock()

	if !app.CancelLogin() {
		t.Fatal("nothing was cancelled")
	}
	if st := app.Status(); st.Busy || st.Waiting || st.LoginURL != "" {
		t.Fatalf("after cancel %+v", st)
	}
	select {
	case r := <-first:
		if !errors.Is(r.err, ErrLoginCancelled) {
			t.Fatalf("first login ended with %v", r.err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the cancelled login did not return")
	}
	if app.CancelLogin() {
		t.Fatal("a second cancel found a login")
	}

	// and a new login starts at once, with a page of its own
	second := make(chan error, 1)
	go func() {
		_, err := app.Login(context.Background(), "cn", "Relay Launcher test", "en-US", open)
		second <- err
	}()
	waitFor(t, "the new login to wait", func() bool { return app.Status().LoginURL != "" })
	if now := app.Status().LoginURL; now == "" || now == st.LoginURL {
		t.Fatalf("new login url %q", now)
	}
	app.CancelLogin()
	if err := <-second; !errors.Is(err, ErrLoginCancelled) {
		t.Fatalf("new login ended with %v", err)
	}
}

// A browser that could not be started leaves the login waiting with its
// link, for 复制链接, rather than failing it.
func TestLoginWaitsWhenTheBrowserFails(t *testing.T) {
	line := Line{ID: "cn", Harness: "http://127.0.0.1:1", Data: "https://api.x6.ai"}
	app := &App{Dir: t.TempDir(), Resolve: func(string) (Line, error) { return line, nil }}
	defer app.Stop()
	done := make(chan error, 1)
	go func() {
		_, err := app.Login(context.Background(), "cn", "t", "", func(string) error { return errors.New("no browser") })
		done <- err
	}()
	waitFor(t, "the login to wait", func() bool { return app.Status().LoginURL != "" })
	app.CancelLogin()
	if err := <-done; !errors.Is(err, ErrLoginCancelled) {
		t.Fatalf("ended with %v", err)
	}
}

// Logging out while a login waits ends that login too.
func TestLogoutCancelsWaitingLogin(t *testing.T) {
	line := Line{ID: "cn", Harness: "http://127.0.0.1:1", Data: "https://api.x6.ai"}
	old := Unwire
	Unwire = func() error { return nil }
	oldDrop := DropKey
	DropKey = func() error { return nil }
	t.Cleanup(func() { Unwire, DropKey = old, oldDrop })
	app := &App{Dir: t.TempDir(), Resolve: func(string) (Line, error) { return line, nil }}
	defer app.Stop()
	done := make(chan error, 1)
	go func() {
		_, err := app.Login(context.Background(), "cn", "t", "", func(string) error { return nil })
		done <- err
	}()
	waitFor(t, "the login to wait", func() bool { return app.Status().LoginURL != "" })
	if err := app.Logout(context.Background()); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if !errors.Is(err, ErrLoginCancelled) {
			t.Fatalf("ended with %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the login kept waiting after logout")
	}
	if st := app.Status(); st.Busy || st.Waiting {
		t.Fatalf("after logout %+v", st)
	}
}
