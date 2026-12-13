package caps

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestGitHubIsThePrimaryRulesHost(t *testing.T) {
	e := EndpointList()
	const primary = "https://raw.githubusercontent.com/saigonyangan-dev/magpie/cursor/relay-launcher-82fa/rules/relay-rules.json"
	if e.Primary != primary {
		t.Fatalf("primary %s", e.Primary)
	}
	// jsDelivr first: reachable from mainland China when GitHub raw is
	// not (Chatwoot #814). x6.ai stays as a later mirror.
	want := []string{"https://cdn.jsdelivr.net/gh/saigonyangan-dev/relay-rules@main/relay-rules.json", "https://x6.ai/relay/rules.json"}
	if strings.Join(e.Mirrors, " ") != strings.Join(want, " ") {
		t.Fatalf("mirrors %v", e.Mirrors)
	}
}

func TestBlankMirrorIsNotRequested(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	rulesPublic = pub
	t.Cleanup(func() {
		rulesPublic = nil
		_ = installBundled()
	})
	good := signedDoc(t, priv, 1, "second-rev")
	mirror := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ".sig") {
			w.Write(good.sigText)
			return
		}
		w.Write(good.body)
	}))
	defer mirror.Close()
	primary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "missing", http.StatusNotFound)
	}))
	defer primary.Close()
	got := refresh(context.Background(), t.TempDir(), pub, Endpoints{
		Primary: primary.URL + "/rules.json",
		Mirrors: []string{"", "  ", mirror.URL + "/rules.json"},
	})
	if !got.OK || got.Source != "mirror" || got.Revision != "second-rev" {
		t.Fatalf("%+v", got)
	}
	kept := refresh(context.Background(), t.TempDir(), pub, Endpoints{
		Primary: primary.URL + "/rules.json",
		Mirrors: []string{""},
	})
	if kept.OK || !kept.Kept || kept.Revision != "second-rev" {
		t.Fatalf("%+v", kept)
	}
	if strings.Contains(kept.Error, "unsupported protocol") || strings.Contains(kept.Error, `Get ""`) {
		t.Fatalf("blank mirror was requested: %s", kept.Error)
	}
}

func TestBundledRulesVerifyAndNameEveryAgent(t *testing.T) {
	if err := installBundled(); err != nil {
		t.Fatal(err)
	}
	rev, src, schema := Status()
	if src != "bundled" || schema != Schema || rev == "" {
		t.Fatalf("status %s %s %d", rev, src, schema)
	}
	for _, id := range []string{"claude", "claude-desktop", "codex", "gemini", "opencode", "cherrystudio", "antigravity", "kimi", "workbuddy", "dsh"} {
		if _, ok := Agent(id); !ok {
			t.Fatalf("missing agent %s", id)
		}
	}
	pub, err := os.ReadFile("rulespub.key")
	if err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile("../../rules/relay-rules.json")
	if err != nil {
		t.Fatal(err)
	}
	sigText, err := os.ReadFile("../../rules/relay-rules.json.sig")
	if err != nil {
		t.Fatal(err)
	}
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(sigText)))
	if err != nil {
		t.Fatal(err)
	}
	if !ed25519.Verify(pub, body, sig) {
		t.Fatal("published rules file does not verify")
	}
	if string(body) != string(bundledDoc) {
		t.Fatal("published rules file differs from the copy embedded in the launcher")
	}
}

func TestBadSignatureDoesNotReplaceTheLastGood(t *testing.T) {
	if err := installBundled(); err != nil {
		t.Fatal(err)
	}
	rev, _, _ := Status()
	t.Cleanup(func() { _ = installBundled() })
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	good := signedDoc(t, priv, 1, "unit-good")
	if err := accept(good.body, good.sig, pub, "test"); err != nil {
		t.Fatal(err)
	}
	bad := append([]byte{}, good.body...)
	bad[20] ^= 0x1
	if err := accept(bad, good.sig, pub, "test"); err == nil {
		t.Fatal("tampered document was accepted")
	}
	if got, _, _ := Status(); got != "unit-good" {
		t.Fatalf("revision after a bad signature: %s", got)
	}
	newer := signedDoc(t, priv, 2, "unit-new")
	if err := accept(newer.body, newer.sig, pub, "test"); err == nil {
		t.Fatal("schema 2 was accepted")
	}
	if got, _, _ := Status(); got != "unit-good" {
		t.Fatalf("revision after schema 2: %s, want unit-good (was %s)", got, rev)
	}
}

func TestPrimaryFallsBackToMirrorThenCache(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	rulesPublic = pub
	t.Cleanup(func() {
		rulesPublic = nil
		_ = installBundled()
	})
	good := signedDoc(t, priv, 1, "mirror-rev")
	mirror := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ".sig") {
			w.Write(good.sigText)
			return
		}
		w.Write(good.body)
	}))
	defer mirror.Close()
	primary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "missing", http.StatusNotFound)
	}))
	defer primary.Close()
	dir := t.TempDir()
	got := refresh(context.Background(), dir, pub, Endpoints{Primary: primary.URL + "/rules.json", Mirrors: []string{mirror.URL + "/rules.json"}})
	if !got.OK || got.Source != "mirror" || got.Revision != "mirror-rev" {
		t.Fatalf("%+v", got)
	}
	if _, err := os.Stat(dir + "/relay-rules.json"); err != nil {
		t.Fatal(err)
	}
	// A later refresh that fails verification keeps the cache and the
	// document already installed.
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"schema":1,"revision":"nope"}`))
	}))
	defer bad.Close()
	kept := refresh(context.Background(), dir, pub, Endpoints{Primary: bad.URL + "/rules.json"})
	if kept.OK || !kept.Kept || kept.Revision != "mirror-rev" {
		t.Fatalf("%+v", kept)
	}
	os.WriteFile(dir+"/relay-rules.json", []byte("tampered"), 0o600)
	loaded := LoadLocal(dir)
	if loaded.Source == "cache" {
		t.Fatal("tampered cache was installed")
	}
}

type signed struct {
	body    []byte
	sig     []byte
	sigText []byte
}

func signedDoc(t *testing.T, priv ed25519.PrivateKey, schema int, revision string) signed {
	t.Helper()
	doc := map[string]any{
		"schema": schema, "revision": revision,
		"rules":     []map[string]any{{"match": "^glm-5\\.4(?:-discount)?$", "layer": "docs", "efforts": []string{"low", "high", "max"}}},
		"agents":    []map[string]any{{"id": "claude", "name": "Claude Code", "protocol": "anthropic"}},
		"overrides": []any{},
	}
	b, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	sig := ed25519.Sign(priv, b)
	return signed{body: b, sig: sig, sigText: []byte(base64.StdEncoding.EncodeToString(sig))}
}
