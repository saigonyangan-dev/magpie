// Command relay-matrix sends one request per model, agent, effort and
// kind through the local gateway to the X6 relay. It is the v0.1.15
// compatibility gate. The key is a file. It is never printed.
//
//	go run -tags relayonly ./cmd/relay-matrix -key <file> -out results.jsonl
package main

import (
	"bytes"
	"compress/zlib"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"hash/crc32"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/yetone/magpie/internal/agent"
	"github.com/yetone/magpie/internal/caps"
	"github.com/yetone/magpie/internal/catalog"
	"github.com/yetone/magpie/internal/gateway"
	"github.com/yetone/magpie/internal/provider"
)

func main() {
	keyPath := flag.String("key", "", "file containing the X6 API key")
	outPath := flag.String("out", "matrix.jsonl", "results, one JSON object per line")
	probePath := flag.String("probe", "internal/caps/probe.json", "probe snapshot")
	phase := flag.String("phase", "all", "1 (one text effort per pair), 2 (the rest), or all")
	jobs := flag.Int("jobs", 4, "requests in flight")
	only := flag.String("only", "", "model id substring filter")
	timeout := flag.Duration("timeout", 150*time.Second, "one request")
	full := flag.Bool("full", false, "test every effort and kind, including models the direct probe saw fail")
	reportOnly := flag.Bool("report", false, "print the discrepancy and agent tables and exit")
	resumePath := flag.String("resume", "", "jsonl of results already recorded; those pairs are not sent again")
	flag.Parse()
	if *reportOnly {
		if err := writeReport(*probePath, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if *keyPath == "" {
		fmt.Fprintln(os.Stderr, "relay-matrix needs -key")
		os.Exit(2)
	}
	keyb, err := os.ReadFile(*keyPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "key file:", err)
		os.Exit(1)
	}
	key := strings.TrimSpace(string(keyb))
	if key == "" {
		fmt.Fprintln(os.Stderr, "key file is empty")
		os.Exit(1)
	}
	home, err := os.MkdirTemp("", "relay-matrix-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer os.RemoveAll(home)
	os.Setenv("HOME", home)
	os.Setenv("USERPROFILE", home)
	os.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	_ = agent.All()

	probes, err := readProbe(*probePath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var ids []string
	for id := range probes {
		if wanted(id, *only) {
			ids = append(ids, id)
		}
	}
	sortStrings(ids)
	if err := provider.Save(provider.Provider{
		ID: "x6-relay", Name: "X6", Preset: "x6-relay", Key: key,
		Chat: "https://api.x6.ai/v1", Responses: "https://api.x6.ai/v1", Anthropic: "https://api.x6.ai",
		Models: ids,
	}); err != nil {
		fmt.Fprintln(os.Stderr, "save provider:", err)
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	listed, ferr := catalog.Fetch(ctx, "https://api.x6.ai/v1", key, false, nil)
	cancel()
	if ferr != nil {
		fmt.Fprintf(os.Stderr, "model list: %s\n", scrub(ferr.Error(), key))
	} else if err := catalog.SaveLive("x6-relay", "https://api.x6.ai/v1", listed); err != nil {
		fmt.Fprintln(os.Stderr, "save list:", err)
	} else {
		fmt.Fprintf(os.Stderr, "model list: %d\n", len(listed))
	}

	gw := httptest.NewServer(gateway.New().Handler())
	defer gw.Close()
	client := &http.Client{Timeout: *timeout}

	done, kept, err := loadDone(*resumePath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var gate, rest []task
	for _, id := range ids {
		fact := factFor(id, probes[id])
		suspect := probeFailed(probes[id])
		for _, ag := range caps.Agents() {
			plan := caps.PlanFor(ag.ID, id, fact)
			if plan.Skip || caps.Hidden(id) {
				gate = append(gate, task{Agent: ag.ID, Model: id, Kind: "skip", Skip: true, Note: plan.Note})
				continue
			}
			efforts := plan.Efforts
			if len(efforts) == 0 {
				efforts = []string{""}
			}
			def := plan.Effort
			if def == "" {
				def = efforts[0]
			}
			for _, effort := range efforts {
				for _, kind := range kindsFor(plan) {
					if *phase == "1" && (kind != "text" || effort != def) {
						continue
					}
					if *phase == "2" && kind == "text" && effort == def {
						continue
					}
					if suspect && !*full && !(kind == "text" && effort == def) {
						continue
					}
					t := task{
						Agent: ag.ID, Model: id, Effort: effort, Kind: kind,
						Protocol: plan.Protocol, Suspect: suspect, Gate: kind == "text" && effort == def,
					}
					if t.Gate {
						gate = append(gate, t)
					} else {
						rest = append(rest, t)
					}
				}
			}
		}
	}
	fmt.Fprintf(os.Stderr, "gate %d rest %d already %d models %d\n", len(gate), len(rest), len(done), len(ids))

	f, err := os.OpenFile(*outPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer f.Close()
	if _, err := f.Write(kept); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var mu sync.Mutex
	enc := json.NewEncoder(f)
	n := *jobs
	if n < 1 {
		n = 1
	}
	run := func(tasks []task) {
		var pending []task
		for _, t := range tasks {
			if _, seen := done[t.key()]; seen {
				continue
			}
			pending = append(pending, t)
		}
		fmt.Fprintf(os.Stderr, "sending %d\n", len(pending))
		var wg sync.WaitGroup
		ch := make(chan task)
		wg.Add(n)
		for i := 0; i < n; i++ {
			go func() {
				defer wg.Done()
				for t := range ch {
					res := runOne(client, gw.URL, key, t)
					mu.Lock()
					done[t.key()] = res.OK || res.Skip
					_ = enc.Encode(res)
					fmt.Fprintf(os.Stderr, "%s %s %s %s %s\n", mark(res), res.Agent, res.Model, res.Kind, res.Effort)
					mu.Unlock()
				}
			}()
		}
		for _, t := range pending {
			ch <- t
		}
		close(ch)
		wg.Wait()
	}
	run(gate)
	var follow []task
	for _, t := range rest {
		if ok := done[task{Agent: t.Agent, Model: t.Model, Kind: "text", Effort: gateEffort(gate, t)}.key()]; ok {
			follow = append(follow, t)
		}
	}
	fmt.Fprintf(os.Stderr, "follow %d\n", len(follow))
	run(follow)
	failN := 0
	for _, ok := range done {
		if !ok {
			failN++
		}
	}
	fmt.Fprintf(os.Stderr, "recorded %d fail %d\n", len(done), failN)
	if failN > 0 {
		os.Exit(1)
	}
}

func (t task) key() string {
	return t.Agent + "\t" + t.Model + "\t" + t.Kind + "\t" + t.Effort
}

func gateEffort(gate []task, t task) string {
	for _, g := range gate {
		if g.Gate && g.Agent == t.Agent && g.Model == t.Model {
			return g.Effort
		}
	}
	return t.Effort
}

func loadDone(path string) (map[string]bool, []byte, error) {
	done := map[string]bool{}
	if path == "" {
		return done, nil, nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	var kept []byte
	for _, line := range bytes.Split(b, []byte("\n")) {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		var r result
		if json.Unmarshal(line, &r) != nil {
			continue
		}
		if r.OK || r.Skip {
			done[task{Agent: r.Agent, Model: r.Model, Kind: r.Kind, Effort: r.Effort}.key()] = true
			kept = append(kept, line...)
			kept = append(kept, '\n')
		}
	}
	return done, kept, nil
}

func mark(r result) string {
	if r.Skip {
		return "SKIP"
	}
	if r.OK {
		return "OK"
	}
	return "FAIL " + r.Why
}

type task struct {
	Agent, Model, Effort, Kind, Protocol, Note string
	Skip, Suspect, Gate                        bool
}

type result struct {
	Agent    string `json:"agent"`
	Model    string `json:"model"`
	Effort   string `json:"effort,omitempty"`
	Kind     string `json:"kind"`
	Protocol string `json:"protocol,omitempty"`
	OK       bool   `json:"ok"`
	Skip     bool   `json:"skip,omitempty"`
	Suspect  bool   `json:"suspect,omitempty"`
	Status   int    `json:"status,omitempty"`
	Why      string `json:"why,omitempty"`
	Note     string `json:"note,omitempty"`
	Millis   int64  `json:"ms"`
}

func runOne(client *http.Client, base, key string, t task) result {
	res := result{Agent: t.Agent, Model: t.Model, Effort: t.Effort, Kind: t.Kind, Protocol: t.Protocol, Suspect: t.Suspect}
	if t.Skip {
		res.OK = true
		res.Skip = true
		res.Note = t.Note
		return res
	}
	var last result
	for attempt := 0; attempt < 3; attempt++ {
		last = askOnce(client, base, key, t)
		if last.OK || last.Skip || !retryableResult(last) {
			return last
		}
		last.Note = fmt.Sprintf("attempt %d: %s", attempt+1, last.Note)
		time.Sleep(time.Duration(attempt+1) * time.Second)
	}
	return last
}

func askOnce(client *http.Client, base, key string, t task) result {
	res := result{Agent: t.Agent, Model: t.Model, Effort: t.Effort, Kind: t.Kind, Protocol: t.Protocol, Suspect: t.Suspect}
	req, err := build(base, t)
	if err != nil {
		res.Why = err.Error()
		return res
	}
	start := time.Now()
	resp, err := client.Do(req)
	res.Millis = time.Since(start).Milliseconds()
	if err != nil {
		res.Why = scrub(err.Error(), key)
		return res
	}
	defer resp.Body.Close()
	body, rerr := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	res.Status = resp.StatusCode
	if rerr != nil {
		res.Why = scrub(rerr.Error(), key)
		snip := scrub(string(body), key)
		if len(snip) > 240 {
			snip = snip[:240]
		}
		res.Note = snip
		return res
	}
	ok, why := judge(resp.StatusCode, body)
	res.OK = ok
	res.Why = scrub(why, key)
	if !ok {
		snip := scrub(string(body), key)
		if len(snip) > 240 {
			snip = snip[:240]
		}
		res.Note = snip
	}
	return res
}

// retryableResult is a flake the same pair is asked again for: a timeout,
// a 429 or 5xx, a 400 the relay worded as busy, or a 200 that carried
// only keepalive comments.
func retryableResult(r result) bool {
	if r.Status == 429 || r.Status >= 500 {
		return true
	}
	why := strings.ToLower(r.Why)
	if strings.Contains(why, "timeout") || strings.Contains(why, "deadline") || strings.Contains(why, "reset") || strings.Contains(why, "eof") || strings.Contains(why, "stream error") || strings.Contains(why, "connection lost") {
		return true
	}
	blob := why + " " + strings.ToLower(r.Note)
	if strings.Contains(blob, "暂时不可用") || strings.Contains(blob, "temporarily unavailable") || strings.Contains(blob, "busy:") || strings.Contains(blob, "balance check unavailable") {
		return true
	}
	note := strings.ToLower(r.Note)
	if r.Status == 200 && strings.Contains(note, "keepalive") && !strings.Contains(note, "data:") {
		return true
	}
	if r.Why == "malformed stream" || r.Why == "body is not json or a stream" || r.Why == "empty body" {
		return true
	}
	return false
}

func judge(status int, body []byte) (bool, string) {
	if status < 200 || status >= 300 {
		return false, fmt.Sprintf("HTTP %d", status)
	}
	body = bytes.TrimSpace(body)
	if len(body) == 0 {
		return false, "empty body"
	}
	if bytes.Contains(body, []byte("data:")) {
		return judgeSSE(body)
	}
	if !json.Valid(body) {
		return false, "body is not json or a stream"
	}
	if errorObject(body) {
		return false, "error object"
	}
	return true, ""
}

func judgeSSE(body []byte) (bool, string) {
	saw := false
	for _, line := range bytes.Split(body, []byte("\n")) {
		line = bytes.TrimSpace(line)
		if !bytes.HasPrefix(line, []byte("data:")) {
			continue
		}
		payload := bytes.TrimSpace(bytes.TrimPrefix(line, []byte("data:")))
		if len(payload) == 0 || bytes.Equal(payload, []byte("[DONE]")) {
			continue
		}
		saw = true
		if json.Valid(payload) && errorObject(payload) {
			return false, "stream error"
		}
	}
	if !saw {
		return false, "malformed stream"
	}
	return true, ""
}

func errorObject(body []byte) bool {
	var m map[string]json.RawMessage
	if json.Unmarshal(body, &m) != nil {
		return false
	}
	if _, ok := m["error"]; !ok {
		return false
	}
	for _, k := range []string{"choices", "content", "candidates", "output"} {
		if _, ok := m[k]; ok {
			return false
		}
	}
	return true
}

func kindsFor(p caps.Plan) []string {
	out := []string{"text"}
	if p.Tools {
		out = append(out, "tools")
	}
	if p.Image {
		out = append(out, "image")
	}
	return out
}

func factFor(id string, raw map[string]any) caps.Fact {
	var levels []string
	if v, ok := raw["x6Efforts"].([]any); ok {
		for _, e := range v {
			if s, ok := e.(string); ok {
				levels = append(levels, s)
			}
		}
	}
	in := caps.Input{
		X6Efforts: levels, X6Known: raw["x6Efforts"] != nil,
		MagpieEfforts: catalog.EffortsOf(id),
		MagpieContext: catalog.ContextOf(id),
		MagpieOutput:  catalog.OutputOf(id),
	}
	return caps.Resolve(id, in)
}

func probeFailed(raw map[string]any) bool {
	low, _ := raw["low"].(map[string]any)
	high, _ := raw["high"].(map[string]any)
	ls, _ := low["status"].(float64)
	hs, _ := high["status"].(float64)
	return ls >= 500 && hs >= 500
}

func readProbe(path string) (map[string]map[string]any, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var doc struct {
		Models map[string]map[string]any `json:"models"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		return nil, err
	}
	if len(doc.Models) == 0 {
		return nil, fmt.Errorf("%s has no models", path)
	}
	return doc.Models, nil
}

func wanted(id, only string) bool {
	if strings.TrimSpace(only) == "" {
		return true
	}
	for _, part := range strings.Split(only, ",") {
		part = strings.TrimSpace(part)
		if part != "" && strings.Contains(id, part) {
			return true
		}
	}
	return false
}

func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		j := i
		for j > 0 && s[j] < s[j-1] {
			s[j], s[j-1] = s[j-1], s[j]
			j--
		}
	}
}

func scrub(s, key string) string {
	if key != "" {
		s = strings.ReplaceAll(s, key, "***")
	}
	return s
}

// pixelPNG is a 64×64 solid red PNG. A 1×1 pixel is under the minimum
// Grok and Qwen publish, so a model that sees still answers 400.
func pixelPNG() string {
	const w, h = 64, 64
	raw := make([]byte, h*(1+w*3))
	for y := 0; y < h; y++ {
		i := y * (1 + w*3)
		for x := 0; x < w; x++ {
			j := i + 1 + x*3
			raw[j], raw[j+1], raw[j+2] = 220, 30, 30
		}
	}
	var buf bytes.Buffer
	buf.Write([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'})
	write := func(kind string, data []byte) {
		var b bytes.Buffer
		binary.Write(&b, binary.BigEndian, uint32(len(data)))
		b.WriteString(kind)
		b.Write(data)
		sum := crc32.ChecksumIEEE(append([]byte(kind), data...))
		binary.Write(&b, binary.BigEndian, sum)
		buf.Write(b.Bytes())
	}
	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr[0:4], w)
	binary.BigEndian.PutUint32(ihdr[4:8], h)
	ihdr[8], ihdr[9] = 8, 2
	var z bytes.Buffer
	zw := zlib.NewWriter(&z)
	_, _ = zw.Write(raw)
	_ = zw.Close()
	write("IHDR", ihdr)
	write("IDAT", z.Bytes())
	write("IEND", nil)
	return base64.StdEncoding.EncodeToString(buf.Bytes())
}

func build(base string, t task) (*http.Request, error) {
	model := "x6-relay/" + t.Model
	var path string
	var body []byte
	var err error
	switch t.Protocol {
	case "anthropic":
		path = "/v1/messages"
		asked := model
		effort := t.Effort
		if t.Agent == "claude-desktop" && effort != "" {
			asked = model + ":" + effort
			effort = ""
		}
		body, err = json.Marshal(anthropicBody(asked, effort, t.Kind))
	case "responses":
		path = "/v1/responses"
		body, err = json.Marshal(responsesBody(model, t.Effort, t.Kind))
	case "gemini":
		path = "/v1beta/models/" + model + ":streamGenerateContent"
		body, err = json.Marshal(geminiBody(t.Effort, t.Kind))
	default:
		path = "/v1/chat/completions"
		body, err = json.Marshal(chatBody(model, t.Effort, t.Kind))
	}
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(http.MethodPost, base+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", userAgent(t.Agent))
	if t.Protocol == "anthropic" {
		req.Header.Set("x-api-key", "local")
		req.Header.Set("anthropic-version", "2023-06-01")
	} else {
		req.Header.Set("Authorization", "Bearer local")
	}
	if t.Agent == "codex" {
		req.Header.Set("originator", "codex")
	}
	return req, nil
}

func userAgent(agent string) string {
	switch agent {
	case "claude":
		return "claude-cli/2.1.0"
	case "claude-desktop":
		return "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Claude/1.0.0"
	case "codex":
		return "codex_cli_rs/0.99.0"
	case "gemini":
		return "gemini-cli/0.1.0"
	case "opencode":
		return "opencode/1.0.0"
	case "cherrystudio":
		return "cherrystudio/1.0.0"
	case "antigravity":
		return "antigravity/hub/1.0.0"
	case "kimi":
		return "kimi-code-cli/1.0.0"
	case "workbuddy":
		return "workbuddy/1.0.0"
	case "dsh":
		return "deepseek-harness/0.2.2"
	default:
		return agent + "/1.0"
	}
}

func anthropicBody(model, effort, kind string) map[string]any {
	msg := map[string]any{"role": "user", "content": contentAnthropic(kind)}
	m := map[string]any{
		"model": model, "max_tokens": 8192, "stream": true,
		"messages": []any{msg},
	}
	if effort != "" {
		m["output_config"] = map[string]any{"effort": effort}
	}
	if kind == "tools" {
		m["tools"] = []any{map[string]any{
			"name": "ping", "description": "Reply ok",
			"input_schema": map[string]any{"type": "object", "properties": map[string]any{"x": map[string]any{"type": "string"}}},
		}}
	}
	return m
}

func contentAnthropic(kind string) any {
	if kind != "image" {
		return "Reply with the single word ok."
	}
	return []any{
		map[string]any{"type": "text", "text": "What color is this pixel? Reply with one word."},
		map[string]any{"type": "image", "source": map[string]any{"type": "base64", "media_type": "image/png", "data": pixelPNG()}},
	}
}

func chatBody(model, effort, kind string) map[string]any {
	m := map[string]any{
		"model": model, "max_tokens": 2048, "stream": true,
		"messages": []any{map[string]any{"role": "user", "content": contentChat(kind)}},
	}
	if effort != "" {
		m["reasoning_effort"] = effort
	}
	if kind == "tools" {
		m["tools"] = []any{map[string]any{
			"type": "function",
			"function": map[string]any{
				"name": "ping", "description": "Reply ok",
				"parameters": map[string]any{"type": "object", "properties": map[string]any{"x": map[string]any{"type": "string"}}},
			},
		}}
	}
	return m
}

func contentChat(kind string) any {
	if kind != "image" {
		return "Reply with the single word ok."
	}
	return []any{
		map[string]any{"type": "text", "text": "What color is this pixel? Reply with one word."},
		map[string]any{"type": "image_url", "image_url": map[string]any{"url": "data:image/png;base64," + pixelPNG()}},
	}
}

func responsesBody(model, effort, kind string) map[string]any {
	m := map[string]any{
		"model": model, "max_output_tokens": 2048, "stream": true,
		"input": contentResponses(kind),
	}
	if effort != "" {
		m["reasoning"] = map[string]any{"effort": effort}
	}
	if kind == "tools" {
		m["tools"] = []any{map[string]any{
			"type": "function",
			"name": "ping", "description": "Reply ok",
			"parameters": map[string]any{"type": "object", "properties": map[string]any{"x": map[string]any{"type": "string"}}},
		}}
	}
	return m
}

func contentResponses(kind string) any {
	if kind != "image" {
		return "Reply with the single word ok."
	}
	return []any{map[string]any{
		"role": "user",
		"content": []any{
			map[string]any{"type": "input_text", "text": "What color is this pixel? Reply with one word."},
			map[string]any{"type": "input_image", "image_url": "data:image/png;base64," + pixelPNG()},
		},
	}}
}

func geminiBody(effort, kind string) map[string]any {
	parts := []any{map[string]any{"text": "Reply with the single word ok."}}
	if kind == "image" {
		parts = []any{
			map[string]any{"text": "What color is this pixel? Reply with one word."},
			map[string]any{"inlineData": map[string]any{"mimeType": "image/png", "data": pixelPNG()}},
		}
	}
	gc := map[string]any{"maxOutputTokens": 2048}
	if effort != "" {
		gc["thinkingConfig"] = map[string]any{"thinkingLevel": effort}
	}
	m := map[string]any{
		"contents":         []any{map[string]any{"role": "user", "parts": parts}},
		"generationConfig": gc,
	}
	if kind == "tools" {
		m["tools"] = []any{map[string]any{"functionDeclarations": []any{
			map[string]any{
				"name": "ping", "description": "Reply ok",
				"parameters": map[string]any{"type": "object", "properties": map[string]any{"x": map[string]any{"type": "string"}}},
			},
		}}}
	}
	return m
}
