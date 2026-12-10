package relayupdate

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"0.1.25", "v0.1.24d-relay", true},
		{"0.1.24d", "v0.1.24c-relay", true},
		{"0.1.24a", "0.1.24", true},
		{"0.1.24", "0.1.24a", false},
		{"0.1.24d", "v0.1.24d-relay", false},
		{"0.2.0", "0.1.99z", true},
		{"0.1.24aa", "0.1.24z", true},
		{"junk", "0.1.24", false},
		{"0.1.24", "junk", false},
	} {
		if got := Newer(c.a, c.b); got != c.want {
			t.Errorf("Newer(%q,%q)=%v want %v", c.a, c.b, got, c.want)
		}
	}
	if Plain("v0.1.24d-relay") != "0.1.24d" {
		t.Fatal(Plain("v0.1.24d-relay"))
	}
}

func TestEmbeddedKeyIsAKey(t *testing.T) {
	if len(releasePub) != ed25519.PublicKeySize {
		t.Fatalf("releasepub.key is %d bytes", len(releasePub))
	}
}

func TestFetchVerifyDownload(t *testing.T) {
	pk, sk, _ := ed25519.GenerateKey(rand.Reader)
	pubOverride = pk
	defer func() { pubOverride = nil }()
	file := []byte("new setup bytes")
	sum := sha256.Sum256(file)
	var srv *httptest.Server
	mux := http.NewServeMux()
	srv = httptest.NewServer(mux)
	defer srv.Close()
	m := Manifest{Schema: 1, Version: "0.1.25", Tag: "v0.1.25-relay", Assets: map[string]Asset{
		Platform(): {Name: "RelayLauncher-Setup.exe", Size: int64(len(file)), SHA256: hex.EncodeToString(sum[:]), URLs: []string{srv.URL + "/broken", srv.URL + "/file"}},
	}}
	body, _ := json.Marshal(m)
	sig := base64.StdEncoding.EncodeToString(ed25519.Sign(sk, body))
	mux.HandleFunc("/update.json", func(w http.ResponseWriter, r *http.Request) { w.Write(body) })
	mux.HandleFunc("/update.json.sig", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(sig)) })
	mux.HandleFunc("/bad.json", func(w http.ResponseWriter, r *http.Request) { w.Write(append(body, ' ')) })
	mux.HandleFunc("/bad.json.sig", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(sig)) })
	mux.HandleFunc("/file", func(w http.ResponseWriter, r *http.Request) { w.Write(file) })
	mux.HandleFunc("/broken", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("tampered bytes!")) })

	old := Feeds
	defer func() { Feeds = old }()
	Feeds = []string{srv.URL + "/bad.json", srv.URL + "/update.json"}
	got, err := Fetch(context.Background())
	if err != nil || got.Version != "0.1.25" {
		t.Fatalf("Fetch: %v %+v", err, got)
	}
	Feeds = []string{srv.URL + "/bad.json"}
	if _, err := Fetch(context.Background()); err == nil {
		t.Fatal("a manifest changed after signing was accepted")
	}

	dir := t.TempDir()
	path, err := Download(context.Background(), got.Assets[Platform()], dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(path); string(b) != string(file) || filepath.Base(path) != "RelayLauncher-Setup.exe" {
		t.Fatalf("downloaded %q to %s", b, path)
	}

	u := &Updater{Current: "v0.1.24d-relay"}
	Feeds = []string{srv.URL + "/update.json"}
	s := u.Check(context.Background())
	if s.State != "available" || s.Latest != "0.1.25" || s.Current != "0.1.24d" {
		t.Fatalf("Check: %+v", s)
	}
	u2 := &Updater{Current: "v0.1.25-relay"}
	if s := u2.Check(context.Background()); s.State != "latest" {
		t.Fatalf("same version: %+v", s)
	}
}
