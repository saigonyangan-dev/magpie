package caps

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	_ "embed"
)

// Schema is the rules document this launcher knows how to apply.
// A document whose schema is higher is ignored, so an older launcher
// keeps the last set it accepted.
const Schema = 1

//go:embed endpoints.json
var endpointsJSON []byte

//go:embed rulespub.key
var rulesPub []byte

//go:embed bundled/relay-rules.json
var bundledDoc []byte

//go:embed bundled/relay-rules.json.sig
var bundledSig []byte

// Endpoints is where the signed rules are fetched. Primary is the
// GitHub file. Mirrors are tried in order when the primary does not
// verify. A blank mirror is not configured and is not requested; the
// optional second host (x6.ai) is one mirror, used only while that
// URL is set. The signature, not the host, decides whether a file is
// used. The last file that verified stays in the settings cache, and
// the copy embedded in the binary is used when there is no cache.
type Endpoints struct {
	Primary string   `json:"primary"`
	Mirrors []string `json:"mirrors"`
}

// AgentRule is how one agent speaks and where its config is written.
type AgentRule struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Protocol    string            `json:"protocol"`
	Path        string            `json:"path"`
	EffortWhere string            `json:"effortWhere"`
	EffortNames []string          `json:"effortNames,omitempty"`
	Stream      bool              `json:"stream"`
	Auth        string            `json:"auth"`
	Headers     map[string]string `json:"headers,omitempty"`
	Tools       string            `json:"tools"`
	Image       string            `json:"image"`
	ConfigFile  string            `json:"configFile"`
	ConfigKeys  []string          `json:"configKeys"`
	Bugs        []string          `json:"bugs,omitempty"`
}

// Override is one exception found in testing, for one agent and model.
// Agent or model "*" matches the rest. An empty list is a valid document.
type Override struct {
	Agent       string   `json:"agent"`
	Model       string   `json:"model"`
	Efforts     []string `json:"efforts,omitempty"`
	Thinking    string   `json:"thinking,omitempty"`
	StripImages bool     `json:"stripImages,omitempty"`
	StripTools  bool     `json:"stripTools,omitempty"`
	Skip        bool     `json:"skip,omitempty"`
	Note        string   `json:"note,omitempty"`
}

// Document is the signed rules file: model rules, agent rules, and
// pair overrides. Schema is the compatibility gate. Revision is the
// label shown in the window.
type Document struct {
	Schema    int         `json:"schema"`
	Revision  string      `json:"revision"`
	Rules     []rule      `json:"rules"`
	Agents    []AgentRule `json:"agents"`
	Overrides []Override  `json:"overrides"`
}

type installed struct {
	rules     []rule
	agents    []AgentRule
	overrides []Override
	revision  string
	schema    int
	source    string
}

var current atomic.Pointer[installed]

func liveRules() []rule {
	st := current.Load()
	if st == nil {
		return nil
	}
	return st.rules
}

// Status is the rules document in use.
func Status() (revision, source string, schema int) {
	st := current.Load()
	if st == nil {
		return "", "builtin", 0
	}
	return st.revision, st.source, st.schema
}

// Agents is the agent layer in use.
func Agents() []AgentRule {
	st := current.Load()
	if st == nil {
		return nil
	}
	return st.agents
}

// Overrides is the pair exception list in use.
func Overrides() []Override {
	st := current.Load()
	if st == nil {
		return nil
	}
	return st.overrides
}

// Agent returns the rule for id.
func Agent(id string) (AgentRule, bool) {
	id = strings.ToLower(strings.TrimSpace(id))
	for _, a := range Agents() {
		if a.ID == id {
			return a, true
		}
	}
	return AgentRule{}, false
}

func init() {
	_ = installBundled()
}

func installBundled() error {
	return accept(bundledDoc, decodeSig(bundledSig), pub(), "bundled")
}

// rulesPublic is set only by tests. The shipped launcher uses the
// embedded key and no other.
var rulesPublic ed25519.PublicKey

func pub() ed25519.PublicKey {
	if len(rulesPublic) == ed25519.PublicKeySize {
		return rulesPublic
	}
	return ed25519.PublicKey(rulesPub)
}

func decodeSig(b []byte) []byte {
	s := strings.TrimSpace(string(b))
	out, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil
	}
	return out
}

// accept verifies sig over body with pub, then parses and installs.
// A failure leaves the document already in use.
func accept(body, sig []byte, pub ed25519.PublicKey, source string) error {
	st, err := verify(body, sig, pub, source)
	if err != nil {
		return err
	}
	current.Store(st)
	return nil
}

// acceptNewer is accept for a fetched or cached document: one whose
// revision is older than the document in use is refused, so a stale
// mirror (a CDN copy can lag the primary by hours) or a cache left by an
// older launcher never replaces newer rules. Revisions read as
// YYYY-MM-DD.N; one that does not is not compared.
func acceptNewer(body, sig []byte, pub ed25519.PublicKey, source string) error {
	st, err := verify(body, sig, pub, source)
	if err != nil {
		return err
	}
	if in, _, _ := Status(); revisionOlder(st.revision, in) {
		return fmt.Errorf("%w: %s is older than %s in use", errOlder, st.revision, in)
	}
	current.Store(st)
	return nil
}

// errOlder is a document that verified but is older than the one in use.
var errOlder = errors.New("rules revision is older")

// revisionOlder reports a before b, for revisions of the form
// YYYY-MM-DD.N. Either one in another form compares as not older.
func revisionOlder(a, b string) bool {
	ad, an, aok := splitRevision(a)
	bd, bn, bok := splitRevision(b)
	if !aok || !bok {
		return false
	}
	if ad != bd {
		return ad < bd
	}
	return an < bn
}

func splitRevision(r string) (string, int, bool) {
	r = strings.TrimSpace(r)
	i := strings.LastIndexByte(r, '.')
	if i != len("2006-01-02") {
		return "", 0, false
	}
	if _, err := time.Parse("2006-01-02", r[:i]); err != nil {
		return "", 0, false
	}
	n, err := strconv.Atoi(r[i+1:])
	if err != nil || n < 0 {
		return "", 0, false
	}
	return r[:i], n, true
}

// verify checks sig over body with pub and parses the document, without
// installing it.
func verify(body, sig []byte, pub ed25519.PublicKey, source string) (*installed, error) {
	if len(pub) != ed25519.PublicKeySize || len(sig) != ed25519.SignatureSize {
		return nil, errors.New("rules signature is the wrong size")
	}
	if !ed25519.Verify(pub, body, sig) {
		return nil, errors.New("rules signature does not verify")
	}
	var raw struct {
		Schema    int         `json:"schema"`
		Revision  string      `json:"revision"`
		Rules     []rule      `json:"rules"`
		Agents    []AgentRule `json:"agents"`
		Overrides *[]Override `json:"overrides"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, err
	}
	if raw.Schema != Schema {
		return nil, fmt.Errorf("rules schema %d is not %d", raw.Schema, Schema)
	}
	if strings.TrimSpace(raw.Revision) == "" || len(raw.Rules) == 0 || len(raw.Agents) == 0 || raw.Overrides == nil {
		return nil, errors.New("rules document is incomplete")
	}
	compiled := compileRuleSlice(raw.Rules)
	if len(compiled) == 0 {
		return nil, errors.New("rules document has no usable model rule")
	}
	return &installed{
		rules: compiled, agents: append([]AgentRule(nil), raw.Agents...),
		overrides: append([]Override(nil), (*raw.Overrides)...),
		revision:  raw.Revision, schema: raw.Schema, source: source,
	}, nil
}

// FetchResult is what a refresh reports.
type FetchResult struct {
	OK       bool   `json:"ok"`
	Revision string `json:"revision,omitempty"`
	Schema   int    `json:"schema,omitempty"`
	Source   string `json:"source,omitempty"`
	URL      string `json:"url,omitempty"`
	Error    string `json:"error,omitempty"`
	Kept     bool   `json:"kept,omitempty"`
	// UpToDate is set on a refresh that installed nothing because every
	// host that answered had a verified document no newer than the one
	// in use. The hosts were reached, so it is not retried as a failure.
	UpToDate bool `json:"upToDate,omitempty"`
}

// EndpointList is the bundled primary and mirrors.
func EndpointList() Endpoints {
	var e Endpoints
	_ = json.Unmarshal(endpointsJSON, &e)
	return e
}

// LoadLocal installs the bundled document, then the cache when that
// cache still verifies and is not older than the bundled one. A cache
// that does not verify, or one an older launcher left behind, is left
// unused.
func LoadLocal(dir string) FetchResult {
	_ = installBundled()
	body, sig, err := readCache(dir)
	if err != nil {
		rev, src, schema := Status()
		return FetchResult{OK: true, Revision: rev, Schema: schema, Source: src}
	}
	if err := acceptNewer(body, sig, pub(), "cache"); err != nil {
		rev, src, schema := Status()
		return FetchResult{OK: true, Revision: rev, Schema: schema, Source: src, Error: err.Error(), Kept: true}
	}
	rev, src, schema := Status()
	return FetchResult{OK: true, Revision: rev, Schema: schema, Source: src}
}

// Refresh tries the primary URL, then each mirror. The first file
// that verifies is installed and cached. A failure leaves the
// document already in use and does not replace the cache.
func Refresh(ctx context.Context, dir string) FetchResult {
	return refresh(ctx, dir, pub(), EndpointList())
}

func refresh(ctx context.Context, dir string, key ed25519.PublicKey, eps Endpoints) FetchResult {
	var tried []string
	older := false
	try := func(url, source string) FetchResult {
		body, sig, err := pull(ctx, url)
		if err != nil {
			tried = append(tried, url+": "+err.Error())
			return FetchResult{}
		}
		if err := acceptNewer(body, sig, key, source); err != nil {
			if errors.Is(err, errOlder) {
				older = true
			}
			tried = append(tried, url+": "+err.Error())
			return FetchResult{}
		}
		if err := writeCache(dir, body, sig); err != nil {
			tried = append(tried, "cache: "+err.Error())
		}
		rev, src, schema := Status()
		return FetchResult{OK: true, Revision: rev, Schema: schema, Source: src, URL: url}
	}
	if eps.Primary != "" {
		if got := try(eps.Primary, "primary"); got.OK {
			logFetch(got, tried)
			return got
		}
	}
	for _, m := range eps.Mirrors {
		if strings.TrimSpace(m) == "" {
			continue
		}
		if got := try(m, "mirror"); got.OK {
			logFetch(got, tried)
			return got
		}
	}
	rev, src, schema := Status()
	got := FetchResult{Revision: rev, Schema: schema, Source: src, Error: strings.Join(tried, "; "), Kept: !older, UpToDate: older}
	logFetch(got, tried)
	return got
}

// logFetch puts a refresh's outcome in the app log (app.log on the
// desktop): the revision in use, where it came from, and each source
// that failed. URLs carry no key; the rules hosts are public.
func logFetch(r FetchResult, tried []string) {
	if r.OK {
		if len(tried) > 0 {
			log.Printf("rules: revision %s from %s %s (after: %s)", r.Revision, r.Source, r.URL, strings.Join(tried, "; "))
			return
		}
		log.Printf("rules: revision %s from %s %s", r.Revision, r.Source, r.URL)
		return
	}
	if r.UpToDate {
		log.Printf("rules: revision %s (%s) in use is the newest found: %s", r.Revision, r.Source, r.Error)
		return
	}
	log.Printf("rules: fetch failed, keeping revision %s (%s): %s", r.Revision, r.Source, r.Error)
}

var startOnce sync.Once

// refreshEvery is the wait after a fetch that worked. retryAfter is the
// wait after the first, second, third and later fetches that failed in a
// row: a launcher that could not reach any host at start-up (GitHub
// raw is often slow or blocked in mainland China) tries again within
// minutes instead of running an hour on the bundled or cached rules
// (Chatwoot #814).
var (
	refreshEvery = time.Hour
	retryAfter   = []time.Duration{time.Minute, 2 * time.Minute, 5 * time.Minute, 10 * time.Minute}
)

// nextWait is the wait before the next fetch, after fails fetches that
// failed in a row (0 when the last one worked).
func nextWait(fails int) time.Duration {
	if fails <= 0 {
		return refreshEvery
	}
	if fails > len(retryAfter) {
		return retryAfter[len(retryAfter)-1]
	}
	return retryAfter[fails-1]
}

// Start loads the cache, fetches once, and fetches again each hour
// until ctx ends; after a fetch that failed it tries again after 1, 2,
// 5 and then every 10 minutes until one works. A new document replaces
// the one in memory, so the next request uses it without a restart.
func Start(ctx context.Context, dir string) {
	got := LoadLocal(dir)
	if got.Error != "" {
		log.Printf("rules: revision %s from %s (cache not used: %s)", got.Revision, got.Source, got.Error)
	} else {
		log.Printf("rules: revision %s from %s", got.Revision, got.Source)
	}
	startOnce.Do(func() {
		go keepFresh(ctx, func(ctx context.Context) bool {
			r := Refresh(ctx, dir)
			return r.OK || r.UpToDate
		}, sleep)
	})
}

// keepFresh runs fetch now and again after each wait nextWait gives,
// until ctx ends or pause reports it ended.
func keepFresh(ctx context.Context, fetch func(context.Context) bool, pause func(context.Context, time.Duration) bool) {
	fails := 0
	for {
		if ctx.Err() != nil {
			return
		}
		if fetch(ctx) {
			fails = 0
		} else {
			fails++
		}
		wait := nextWait(fails)
		if fails > 0 {
			log.Printf("rules: next fetch in %s", wait)
		}
		if !pause(ctx, wait) {
			return
		}
	}
}

// sleep waits d, and reports false when ctx ended first.
func sleep(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

func pull(ctx context.Context, base string) ([]byte, []byte, error) {
	body, err := get(ctx, base)
	if err != nil {
		return nil, nil, err
	}
	sigText, err := get(ctx, base+".sig")
	if err != nil {
		return nil, nil, err
	}
	sig := decodeSig(sigText)
	if len(sig) != ed25519.SignatureSize {
		return nil, nil, errors.New("signature file is not a signature")
	}
	return body, sig, nil
}

func get(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "RelayLauncher rules")
	cli := &http.Client{Timeout: 12 * time.Second}
	res, err := cli.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, errors.New(res.Status)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	if len(b) == 0 {
		return nil, errors.New("empty rules file")
	}
	return b, nil
}

func cachePaths(dir string) (string, string) {
	return filepath.Join(dir, "relay-rules.json"), filepath.Join(dir, "relay-rules.json.sig")
}

func readCache(dir string) ([]byte, []byte, error) {
	if dir == "" {
		return nil, nil, errors.New("no cache directory")
	}
	bodyPath, sigPath := cachePaths(dir)
	body, err := os.ReadFile(bodyPath)
	if err != nil {
		return nil, nil, err
	}
	sigText, err := os.ReadFile(sigPath)
	if err != nil {
		return nil, nil, err
	}
	sig := decodeSig(sigText)
	if len(sig) != ed25519.SignatureSize {
		return nil, nil, errors.New("cached signature is not a signature")
	}
	return body, sig, nil
}

func writeCache(dir string, body, sig []byte) error {
	if dir == "" {
		return nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	bodyPath, sigPath := cachePaths(dir)
	sigText := append([]byte(base64.StdEncoding.EncodeToString(sig)), '\n')
	if err := writeNew(bodyPath, body); err != nil {
		return err
	}
	return writeNew(sigPath, sigText)
}

func writeNew(path string, b []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
