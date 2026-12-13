package caps

import (
	"context"
	"crypto/ed25519"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Chatwoot #814: a launcher that could not fetch the rules at start-up
// ran an hour on the old ones. A failed fetch is now retried after 1, 2,
// 5, then every 10 minutes, and the hourly rhythm resumes once one works.
func TestFailedFetchRetriesSoonThenHourly(t *testing.T) {
	results := []bool{false, false, false, false, false, true, true, false, true}
	var waits []time.Duration
	i := 0
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	keepFresh(ctx, func(context.Context) bool {
		ok := results[i]
		i++
		return ok
	}, func(_ context.Context, d time.Duration) bool {
		waits = append(waits, d)
		return i < len(results)
	})
	want := []time.Duration{time.Minute, 2 * time.Minute, 5 * time.Minute, 10 * time.Minute, 10 * time.Minute, time.Hour, time.Hour, time.Minute, time.Hour}
	if len(waits) != len(want) {
		t.Fatalf("waits %v, want %v", waits, want)
	}
	for k := range want {
		if waits[k] != want[k] {
			t.Fatalf("wait %d is %s, want %s (all %v)", k, waits[k], want[k], waits)
		}
	}
}

func TestKeepFreshStopsWithContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	calls := 0
	keepFresh(ctx, func(context.Context) bool { calls++; return true }, sleep)
	if calls != 0 {
		t.Fatalf("fetched %d times after the context ended", calls)
	}
	ctx2, cancel2 := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		keepFresh(ctx2, func(context.Context) bool { return false }, sleep)
		close(done)
	}()
	time.Sleep(20 * time.Millisecond)
	cancel2()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("keepFresh did not stop when its context ended")
	}
}

func TestRevisionOrder(t *testing.T) {
	for _, c := range []struct {
		a, b  string
		older bool
	}{
		{"2026-12-12.4", "2026-12-13.1", true},
		{"2026-12-13.9", "2026-12-13.10", true},
		{"2026-12-13.10", "2026-12-13.9", false},
		{"2026-12-13.1", "2026-12-13.1", false},
		{"2026-12-14.1", "2026-12-13.5", false},
		{"unit-good", "2026-12-13.1", false},
		{"2026-12-13.1", "", false},
		{"2026-13-40.1", "2026-12-13.1", false},
	} {
		if got := revisionOlder(c.a, c.b); got != c.older {
			t.Errorf("revisionOlder(%q, %q) = %v, want %v", c.a, c.b, got, c.older)
		}
	}
}

// A mirror that lags (a CDN copy) must not replace newer rules, and a
// host that answered with older rules is not retried as a failure.
func TestStaleMirrorDoesNotDowngrade(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	rulesPublic = pub
	t.Cleanup(func() {
		rulesPublic = nil
		_ = installBundled()
	})
	newer := signedDoc(t, priv, 1, "2026-12-13.1")
	if err := accept(newer.body, newer.sig, pub, "bundled"); err != nil {
		t.Fatal(err)
	}
	stale := signedDoc(t, priv, 1, "2026-12-12.4")
	mirror := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ".sig") {
			w.Write(stale.sigText)
			return
		}
		w.Write(stale.body)
	}))
	defer mirror.Close()
	dir := t.TempDir()
	got := refresh(context.Background(), dir, pub, Endpoints{Mirrors: []string{mirror.URL + "/rules.json"}})
	if got.OK || got.Kept || !got.UpToDate || got.Revision != "2026-12-13.1" {
		t.Fatalf("%+v", got)
	}
	if rev, _, _ := Status(); rev != "2026-12-13.1" {
		t.Fatalf("stale mirror replaced the rules: %s", rev)
	}
	if _, err := os.Stat(filepath.Join(dir, "relay-rules.json")); err == nil {
		t.Fatal("stale document was cached")
	}
}

// A cache an older launcher left behind is not used over newer bundled
// rules after an upgrade.
func TestOlderCacheDoesNotReplaceNewerBundled(t *testing.T) {
	if err := installBundled(); err != nil {
		t.Fatal(err)
	}
	bundledRev, _, _ := Status()
	if _, _, ok := splitRevision(bundledRev); !ok {
		t.Fatalf("bundled revision %q is not YYYY-MM-DD.N", bundledRev)
	}
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	rulesPublic = pub
	t.Cleanup(func() {
		rulesPublic = nil
		_ = installBundled()
	})
	// The bundled document is signed with the real key; with a test key it
	// would not verify, so install a stand-in at the bundled revision.
	stand := signedDoc(t, priv, 1, bundledRev)
	dir := t.TempDir()
	old := signedDoc(t, priv, 1, "2000-01-01.1")
	if err := writeCache(dir, old.body, old.sig); err != nil {
		t.Fatal(err)
	}
	if err := accept(stand.body, stand.sig, pub, "bundled"); err != nil {
		t.Fatal(err)
	}
	if err := acceptNewer(old.body, old.sig, pub, "cache"); err == nil {
		t.Fatal("older cache was accepted over newer rules")
	}
	if rev, src, _ := Status(); rev != bundledRev || src != "bundled" {
		t.Fatalf("in use %s from %s", rev, src)
	}
	newer := signedDoc(t, priv, 1, "2099-01-01.1")
	if err := writeCache(dir, newer.body, newer.sig); err != nil {
		t.Fatal(err)
	}
	if err := acceptNewer(newer.body, newer.sig, pub, "cache"); err != nil {
		t.Fatal(err)
	}
	if rev, src, _ := Status(); rev != "2099-01-01.1" || src != "cache" {
		t.Fatalf("newer cache not used: %s from %s", rev, src)
	}
}
