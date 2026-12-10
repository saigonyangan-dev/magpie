// Package relayupdate keeps Relay Launcher up to date in place.
//
// The launcher reads a small signed manifest (update.json and
// update.json.sig, ed25519 over the file's exact bytes). The signature,
// not the host, decides whether a manifest is used: the key's public
// half is built into the binary (releasepub.key) and the private half
// stays with the publisher. A manifest that names a newer version
// carries each platform's file with its size and SHA-256; the file is
// downloaded, checked against both, and handed to the platform's
// installer step (apply_windows.go, apply_darwin.go). The app then quits
// and the new version starts by itself.
//
// This is not upstream magpie's updater (internal/update), which follows
// usemagpie.ai and stays off in a relay build.
package relayupdate

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/yetone/magpie/internal/netproxy"
)

//go:embed releasepub.key
var releasePub []byte

// pubOverride is for tests.
var pubOverride ed25519.PublicKey

func pub() ed25519.PublicKey {
	if len(pubOverride) == ed25519.PublicKeySize {
		return pubOverride
	}
	return ed25519.PublicKey(releasePub)
}

// Feeds are where the manifest is read, in order. The first one that
// answers with a manifest whose signature verifies wins. RELAY_UPDATE_FEED
// puts one address in front (testing against a local server).
var Feeds = []string{
	"https://raw.githubusercontent.com/saigonyangan-dev/magpie/relay-release/relay/update.json",
	"https://x6.ai/relay/update.json",
}

// Schema is the manifest format this build reads.
const Schema = 1

// Manifest is the signed description of the newest release.
type Manifest struct {
	Schema  int               `json:"schema"`
	Version string            `json:"version"`
	Tag     string            `json:"tag"`
	Date    string            `json:"date,omitempty"`
	Notes   map[string]string `json:"notes,omitempty"`
	Assets  map[string]Asset  `json:"assets"`
}

// Asset is one platform's file.
type Asset struct {
	Name   string   `json:"name"`
	Size   int64    `json:"size"`
	SHA256 string   `json:"sha256"`
	URLs   []string `json:"urls"`
}

// Platform is the manifest key for this machine: "windows" or "darwin".
func Platform() string { return runtime.GOOS }

// Supported reports whether this build can install an update by itself.
func Supported() bool { return runtime.GOOS == "windows" || runtime.GOOS == "darwin" }

var client = func() *http.Client {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.Proxy = netproxy.Func
	netproxy.TrustEnvRoots(t)
	return &http.Client{Transport: t}
}()

// Verify checks sig (base64 text) over body and parses the manifest.
func Verify(body, sig []byte, key ed25519.PublicKey) (*Manifest, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(sig)))
	if err != nil || len(raw) != ed25519.SignatureSize {
		return nil, errors.New("update signature is malformed")
	}
	if len(key) != ed25519.PublicKeySize || !ed25519.Verify(key, body, raw) {
		return nil, errors.New("update signature does not verify")
	}
	var m Manifest
	if err := json.Unmarshal(body, &m); err != nil {
		return nil, err
	}
	if m.Schema != Schema {
		return nil, fmt.Errorf("update manifest schema %d is not %d", m.Schema, Schema)
	}
	if parse(m.Version) == nil {
		return nil, fmt.Errorf("update manifest version %q is not valid", m.Version)
	}
	return &m, nil
}

func get(ctx context.Context, u string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Cache-Control", "no-cache")
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("%s: %s", u, res.Status)
	}
	return io.ReadAll(io.LimitReader(res.Body, limit))
}

func feeds() []string {
	if f := strings.TrimSpace(os.Getenv("RELAY_UPDATE_FEED")); f != "" {
		return append([]string{f}, Feeds...)
	}
	return Feeds
}

// Fetch reads the first manifest that verifies.
func Fetch(ctx context.Context) (*Manifest, error) {
	var errs []string
	for _, f := range feeds() {
		if f == "" {
			continue
		}
		fctx, cancel := context.WithTimeout(ctx, 20*time.Second)
		body, err := get(fctx, f, 1<<20)
		var sig []byte
		if err == nil {
			sig, err = get(fctx, f+".sig", 4096)
		}
		cancel()
		if err != nil {
			errs = append(errs, err.Error())
			continue
		}
		m, err := Verify(body, sig, pub())
		if err != nil {
			errs = append(errs, f+": "+err.Error())
			continue
		}
		return m, nil
	}
	if len(errs) == 0 {
		return nil, errors.New("no update address is configured")
	}
	return nil, errors.New(strings.Join(errs, "; "))
}

// Download fetches a's file into dir, checking its size and SHA-256.
// progress gets bytes done and the total.
func Download(ctx context.Context, a Asset, dir string, progress func(done, total int64)) (string, error) {
	if a.Name == "" || strings.ContainsAny(a.Name, `/\`) || len(a.URLs) == 0 {
		return "", errors.New("the update names no file for this system")
	}
	want, err := hex.DecodeString(strings.ToLower(a.SHA256))
	if err != nil || len(want) != sha256.Size {
		return "", errors.New("the update's checksum is malformed")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	dst := filepath.Join(dir, a.Name)
	var last error
	for _, u := range a.URLs {
		if err := downloadOne(ctx, u, dst, a.Size, want, progress); err != nil {
			last = err
			if ctx.Err() != nil {
				return "", err
			}
			continue
		}
		return dst, nil
	}
	return "", last
}

func downloadOne(ctx context.Context, u, dst string, size int64, want []byte, progress func(done, total int64)) error {
	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return err
	}
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return fmt.Errorf("%s: %s", u, res.Status)
	}
	tmp := dst + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	h := sha256.New()
	var done int64
	buf := make([]byte, 256<<10)
	stall := time.NewTimer(60 * time.Second)
	defer stall.Stop()
	go func() {
		select {
		case <-stall.C:
			res.Body.Close()
		case <-ctx.Done():
		}
	}()
	for {
		n, rerr := res.Body.Read(buf)
		if n > 0 {
			stall.Reset(60 * time.Second)
			if _, werr := f.Write(buf[:n]); werr != nil {
				f.Close()
				os.Remove(tmp)
				return werr
			}
			h.Write(buf[:n])
			done += int64(n)
			if size > 0 && done > size {
				f.Close()
				os.Remove(tmp)
				return errors.New("the download is larger than the update says")
			}
			if progress != nil {
				progress(done, size)
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			f.Close()
			os.Remove(tmp)
			return rerr
		}
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	if size > 0 && done != size {
		os.Remove(tmp)
		return fmt.Errorf("the download is %d bytes, the update says %d", done, size)
	}
	if got := h.Sum(nil); !equal(got, want) {
		os.Remove(tmp)
		return errors.New("the download's checksum does not match the signed update")
	}
	os.Remove(dst)
	return os.Rename(tmp, dst)
}

func equal(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	var d byte
	for i := range a {
		d |= a[i] ^ b[i]
	}
	return d == 0
}

// version is a relay version: three numbers and an optional letter
// revision. 0.1.24 < 0.1.24a < 0.1.24d < 0.1.25.
type version struct {
	n   [3]int
	rev string
}

// parse reads "v0.1.24d-relay", "0.1.24d" or "0.1.25". nil when it is
// not a version.
func parse(s string) *version {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(strings.TrimPrefix(s, "v"), "V")
	s = strings.TrimSuffix(s, "-relay")
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return nil
	}
	var v version
	for i, p := range parts {
		if i == 2 {
			j := 0
			for j < len(p) && p[j] >= '0' && p[j] <= '9' {
				j++
			}
			v.rev = strings.ToLower(p[j:])
			p = p[:j]
			for _, c := range v.rev {
				if c < 'a' || c > 'z' {
					return nil
				}
			}
		}
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return nil
		}
		v.n[i] = n
	}
	return &v
}

// Newer reports whether a is a later version than b.
func Newer(a, b string) bool {
	x, y := parse(a), parse(b)
	if x == nil || y == nil {
		return false
	}
	for i := range 3 {
		if x.n[i] != y.n[i] {
			return x.n[i] > y.n[i]
		}
	}
	if len(x.rev) != len(y.rev) {
		return len(x.rev) > len(y.rev)
	}
	return x.rev > y.rev
}

// Plain is the version as the window shows it: "0.1.24d".
func Plain(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "v")
	return strings.TrimSuffix(s, "-relay")
}

// State is what the window shows.
type State struct {
	// State is idle, checking, latest, available, downloading,
	// installing or error.
	State     string            `json:"state"`
	Current   string            `json:"current"`
	Latest    string            `json:"latest,omitempty"`
	Notes     map[string]string `json:"notes,omitempty"`
	Done      int64             `json:"done,omitempty"`
	Total     int64             `json:"total,omitempty"`
	Error     string            `json:"error,omitempty"`
	Checked   string            `json:"checked,omitempty"`
	Supported bool              `json:"supported"`
}

// Updater checks and installs. One per process.
type Updater struct {
	Current string
	// Quit ends the app once the new version's installer has started.
	Quit func()

	mu       sync.Mutex
	st       State
	manifest *Manifest
	once     sync.Once
}

// Snapshot is the current state.
func (u *Updater) Snapshot() State {
	u.mu.Lock()
	defer u.mu.Unlock()
	s := u.st
	if s.State == "" {
		s.State = "idle"
	}
	s.Current = Plain(u.Current)
	s.Supported = Supported()
	return s
}

func (u *Updater) set(f func(*State)) {
	u.mu.Lock()
	f(&u.st)
	u.mu.Unlock()
}

func (u *Updater) busy() bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.st.State == "checking" || u.st.State == "downloading" || u.st.State == "installing"
}

// Start checks shortly after launch and then every six hours.
func (u *Updater) Start() {
	u.once.Do(func() {
		go func() {
			time.Sleep(15 * time.Second)
			for {
				u.Check(context.Background())
				time.Sleep(6 * time.Hour)
			}
		}()
	})
}

// Check asks the feeds. A manual check that fails says why; a quiet one
// that fails after a newer version was already seen keeps that offer.
func (u *Updater) Check(ctx context.Context) State {
	if u.busy() {
		return u.Snapshot()
	}
	u.set(func(s *State) { s.State = "checking"; s.Error = "" })
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	m, err := Fetch(ctx)
	now := time.Now().Format(time.RFC3339)
	u.mu.Lock()
	u.st.Checked = now
	switch {
	case err != nil && u.manifest != nil:
		u.st.State = "available"
	case err != nil:
		u.st.State = "error"
		u.st.Error = err.Error()
	case Newer(m.Version, u.Current):
		if _, ok := m.Assets[Platform()]; !ok {
			u.st.State = "latest"
			break
		}
		u.manifest = m
		u.st.State = "available"
		u.st.Latest = Plain(m.Version)
		u.st.Notes = m.Notes
	default:
		u.manifest = nil
		u.st.State = "latest"
		u.st.Latest = Plain(m.Version)
	}
	u.mu.Unlock()
	return u.Snapshot()
}

// Install downloads the offered version, starts its installer and quits.
// It returns at once; the window follows the state.
func (u *Updater) Install() State {
	u.mu.Lock()
	m := u.manifest
	if m == nil || u.st.State == "downloading" || u.st.State == "installing" || !Supported() {
		u.mu.Unlock()
		return u.Snapshot()
	}
	a := m.Assets[Platform()]
	u.st.State = "downloading"
	u.st.Done, u.st.Total, u.st.Error = 0, a.Size, ""
	u.mu.Unlock()
	go func() {
		dir, err := os.MkdirTemp("", "relay-update-")
		if err == nil {
			var file string
			file, err = Download(context.Background(), a, dir, func(done, total int64) {
				u.set(func(s *State) { s.Done, s.Total = done, total })
			})
			if err == nil {
				u.set(func(s *State) { s.State = "installing" })
				err = apply(file)
			}
		}
		if err != nil {
			u.set(func(s *State) { s.State = "error"; s.Error = err.Error() })
			return
		}
		// leave the window a moment to show "installing"
		time.Sleep(800 * time.Millisecond)
		if u.Quit != nil {
			u.Quit()
		}
	}()
	return u.Snapshot()
}
