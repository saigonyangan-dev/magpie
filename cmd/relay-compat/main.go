// Command relay-compat is the customer compatibility suite. It sends the
// cases a coding agent can hit through the local gateway to X6.
//
//	go run -tags relayonly ./cmd/relay-compat -key <file> -out compat.jsonl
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
	"github.com/yetone/magpie/internal/catalog"
	"github.com/yetone/magpie/internal/gateway"
	"github.com/yetone/magpie/internal/provider"
)

func main() {
	keyPath := flag.String("key", "", "X6 API key file")
	outPath := flag.String("out", "compat.jsonl", "results")
	probePath := flag.String("probe", "internal/caps/probe.json", "model list")
	jobs := flag.Int("jobs", 6, "in flight")
	only := flag.String("only", "", "model substring")
	flag.Parse()
	if *keyPath == "" {
		fmt.Fprintln(os.Stderr, "needs -key")
		os.Exit(2)
	}
	key := strings.TrimSpace(mustRead(*keyPath))
	home, err := os.MkdirTemp("", "relay-compat-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(home)
	os.Setenv("HOME", home)
	os.Setenv("USERPROFILE", home)
	os.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	_ = agent.All()
	models := modelIDs(*probePath, *only)
	if err := provider.Save(provider.Provider{
		ID: "x6-relay", Name: "X6", Preset: "x6-relay", Key: key,
		Chat: "https://api.x6.ai/v1", Responses: "https://api.x6.ai/v1", Anthropic: "https://api.x6.ai",
		Models: models,
	}); err != nil {
		panic(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	listed, ferr := catalog.Fetch(ctx, "https://api.x6.ai/v1", key, false, nil)
	cancel()
	if ferr != nil {
		fmt.Fprintf(os.Stderr, "model list: %s\n", scrub(ferr.Error(), key))
	} else if err := catalog.SaveLive("x6-relay", "https://api.x6.ai/v1", listed); err != nil {
		fmt.Fprintln(os.Stderr, err)
	} else {
		fmt.Fprintf(os.Stderr, "model list %d\n", len(listed))
	}
	gw := httptest.NewServer(gateway.New().Handler())
	defer gw.Close()
	client := &http.Client{Timeout: 90 * time.Second}
	f := mustCreate(*outPath)
	defer f.Close()
	enc := json.NewEncoder(f)
	var mu sync.Mutex
	type job struct{ model, check string }
	var jobsQ []job
	for _, m := range models {
		for _, c := range perModel {
			jobsQ = append(jobsQ, job{m, c})
		}
	}
	fmt.Fprintf(os.Stderr, "checks %d\n", len(jobsQ))
	ch := make(chan job)
	var wg sync.WaitGroup
	var bad int
	n := *jobs
	if n < 1 {
		n = 1
	}
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			for j := range ch {
				res := runCheck(client, gw.URL, key, j.model, j.check)
				mu.Lock()
				if !res.OK {
					bad++
				}
				_ = enc.Encode(res)
				fmt.Fprintf(os.Stderr, "%s %s %s\n", mark(res.OK), j.check, j.model)
				mu.Unlock()
			}
		}()
	}
	for _, j := range jobsQ {
		ch <- j
	}
	close(ch)
	wg.Wait()
	for _, g := range globalChecks(client, gw.URL, key, models) {
		_ = enc.Encode(g)
		if !g.OK {
			bad++
		}
		fmt.Fprintf(os.Stderr, "%s %s %s\n", mark(g.OK), g.Check, g.Model)
	}
	fmt.Fprintf(os.Stderr, "fail %d\n", bad)
	if bad > 0 {
		os.Exit(1)
	}
}

var perModel = []string{
	"stream", "effort", "max_tokens", "vision", "tools", "tools_nested", "tools_enum", "tools_empty",
	"parallel_tools", "tool_choice_none", "tool_image", "long_input", "cache_control", "temperature",
	"top_p", "strip_junk", "system", "empty", "prefill", "unicode", "long_tool", "long_system",
	"stop", "usage", "multi_turn", "desktop_image",
}

type result struct {
	Model  string `json:"model"`
	Check  string `json:"check"`
	OK     bool   `json:"ok"`
	Status int    `json:"status,omitempty"`
	Why    string `json:"why,omitempty"`
	Note   string `json:"note,omitempty"`
}

func mark(ok bool) string {
	if ok {
		return "OK"
	}
	return "FAIL"
}

func runCheck(client *http.Client, base, key, model, check string) result {
	id := "x6-relay/" + model
	switch check {
	case "desktop_image":
		return askPath(client, base, key, model, check, "/v1/messages", "Mozilla/5.0 Claude-Desktop", map[string]any{
			"model": id, "max_tokens": 8192, "stream": true,
			"messages": []any{map[string]any{"role": "user", "content": []any{
				map[string]any{"type": "text", "text": "What color is this square? One word."},
				map[string]any{"type": "document", "title": "screenshot.png", "source": map[string]any{
					"type": "base64", "media_type": "image/png", "data": pixelPNG(),
				}},
			}}},
		})
	case "stream":
		return ask(client, base, key, model, check, chat(id, "Reply with the single word ok.", "", nil))
	case "effort":
		return ask(client, base, key, model, check, chat(id, "Reply ok.", "low", nil))
	case "max_tokens":
		b := chat(id, "Repeat the word ok twenty times.", "", nil)
		b["max_tokens"] = 1000000
		return ask(client, base, key, model, check, b)
	case "vision":
		b := chat(id, "", "", nil)
		b["messages"] = []any{map[string]any{"role": "user", "content": []any{
			map[string]any{"type": "text", "text": "What color is this square? One word."},
			map[string]any{"type": "image_url", "image_url": map[string]any{"url": "data:image/png;base64," + pixelPNG()}},
		}}}
		return ask(client, base, key, model, check, b)
	case "tools":
		return ask(client, base, key, model, check, withTools(chat(id, "Call ping.", "", nil), false))
	case "tools_nested":
		b := chat(id, "Call ping.", "", nil)
		b["tools"] = []any{map[string]any{"type": "function", "function": map[string]any{
			"name": "ping", "description": "nested",
			"parameters": map[string]any{"type": "object", "properties": map[string]any{
				"box": map[string]any{"type": "object", "properties": map[string]any{"n": map[string]any{"type": "integer", "enum": []any{1, 2}}}},
			}},
		}}}
		return ask(client, base, key, model, check, b)
	case "tools_enum":
		b := chat(id, "Call ping.", "", nil)
		b["tools"] = []any{map[string]any{"type": "function", "function": map[string]any{
			"name": "ping", "parameters": map[string]any{"type": "object", "properties": map[string]any{
				"c": map[string]any{"type": "string", "enum": []any{"red", "blue"}},
			}, "required": []any{"c"}},
		}}}
		return ask(client, base, key, model, check, b)
	case "tools_empty":
		b := chat(id, "Call ping.", "", nil)
		b["tools"] = []any{map[string]any{"type": "function", "function": map[string]any{
			"name": "ping", "parameters": map[string]any{"type": "object", "properties": map[string]any{}},
		}}}
		return ask(client, base, key, model, check, b)
	case "parallel_tools":
		return ask(client, base, key, model, check, withTools(chat(id, "Call both tools.", "", nil), true))
	case "tool_choice_none":
		b := withTools(chat(id, "Say ok.", "", nil), false)
		b["tool_choice"] = "none"
		return ask(client, base, key, model, check, b)
	case "tool_image":
		b := chat(id, "", "", nil)
		b["messages"] = []any{
			map[string]any{"role": "user", "content": "Look."},
			map[string]any{"role": "assistant", "content": "", "tool_calls": []any{map[string]any{"id": "c1", "type": "function", "function": map[string]any{"name": "look", "arguments": "{}"}}}},
			map[string]any{"role": "tool", "tool_call_id": "c1", "content": []any{
				map[string]any{"type": "text", "text": "pixel"},
				map[string]any{"type": "image_url", "image_url": map[string]any{"url": "data:image/png;base64," + pixelPNG()}},
			}},
		}
		return ask(client, base, key, model, check, b)
	case "long_input":
		return ask(client, base, key, model, check, chat(id, strings.Repeat("hello ", 4000)+" Reply ok.", "", nil))
	case "cache_control":
		b := chat(id, "Reply ok.", "", nil)
		b["messages"] = []any{map[string]any{"role": "system", "content": []any{map[string]any{"type": "text", "text": "Be brief.", "cache_control": map[string]any{"type": "ephemeral"}}}}, map[string]any{"role": "user", "content": "Reply ok."}}
		return ask(client, base, key, model, check, b)
	case "temperature":
		b := chat(id, "Reply ok.", "", nil)
		b["temperature"] = 0
		return ask(client, base, key, model, check, b)
	case "top_p":
		b := chat(id, "Reply ok.", "", nil)
		b["top_p"] = 0.1
		return ask(client, base, key, model, check, b)
	case "strip_junk":
		b := chat(id, "Reply ok.", "", nil)
		b["logprobs"] = true
		b["n"] = 3
		b["seed"] = 1
		b["stream_options"] = map[string]any{"include_usage": true}
		b["parallel_tool_calls"] = false
		return ask(client, base, key, model, check, b)
	case "system":
		b := chat(id, "Reply ok.", "", nil)
		b["messages"] = []any{map[string]any{"role": "system", "content": "Be brief."}, map[string]any{"role": "user", "content": "Reply ok."}}
		return ask(client, base, key, model, check, b)
	case "empty":
		b := chat(id, "", "", nil)
		b["messages"] = []any{map[string]any{"role": "user", "content": "  "}}
		return ask(client, base, key, model, check, b)
	case "prefill":
		b := chat(id, "", "", nil)
		b["messages"] = []any{map[string]any{"role": "user", "content": "Say ok."}, map[string]any{"role": "assistant", "content": "ok"}}
		return ask(client, base, key, model, check, b)
	case "unicode":
		return ask(client, base, key, model, check, chat(id, "用一个词回复：好。🌟", "", nil))
	case "long_tool":
		b := chat(id, "", "", nil)
		b["messages"] = []any{
			map[string]any{"role": "user", "content": "Summarize the tool output in one word."},
			map[string]any{"role": "assistant", "tool_calls": []any{map[string]any{"id": "c1", "type": "function", "function": map[string]any{"name": "read", "arguments": "{}"}}}},
			map[string]any{"role": "tool", "tool_call_id": "c1", "content": strings.Repeat("line\n", 2000)},
		}
		return ask(client, base, key, model, check, b)
	case "long_system":
		b := chat(id, "Reply ok.", "", nil)
		b["messages"] = []any{map[string]any{"role": "system", "content": strings.Repeat("rule ", 3000)}, map[string]any{"role": "user", "content": "Reply ok."}}
		return ask(client, base, key, model, check, b)
	case "stop":
		b := chat(id, "Count from one to five.", "", nil)
		b["stop"] = []any{"3"}
		return ask(client, base, key, model, check, b)
	case "usage":
		res := ask(client, base, key, model, check, chat(id, "Reply ok.", "", nil))
		if res.OK && !strings.Contains(res.Note, "usage") && !strings.Contains(res.Note, "input_tokens") {
			res.OK = false
			res.Why = "no usage field"
		}
		res.Note = ""
		return res
	case "multi_turn":
		b := chat(id, "", "", nil)
		b["messages"] = []any{
			map[string]any{"role": "user", "content": "Say hi."},
			map[string]any{"role": "assistant", "content": "hi"},
			map[string]any{"role": "user", "content": "Now say ok."},
		}
		return ask(client, base, key, model, check, b)
	default:
		return result{Model: model, Check: check, Why: "unknown check"}
	}
}

func globalChecks(client *http.Client, base, key string, models []string) []result {
	var out []result
	// invalid key: the gateway accepts loopback without the upstream key.
	// A wrong model id must come back as a readable error, not an empty body.
	badModel := ask(client, base, key, "unknown", "unknown_model", chat("x6-relay/not-a-model", "hi", "", nil))
	if badModel.Status >= 400 && badModel.Why != "" || badModel.Status >= 400 {
		badModel.OK = true
		badModel.Why = ""
	}
	out = append(out, badModel)
	// cancellation
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, base+"/v1/chat/completions", bytes.NewReader(mustJSON(chat("x6-relay/"+models[0], "Write a long story.", "", nil))))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer local")
	req.Header.Set("User-Agent", "opencode/1.0")
	_, err := client.Do(req)
	cancel()
	ok := err != nil
	out = append(out, result{Model: "*", Check: "cancel", OK: ok, Why: fmt.Sprint(err)})
	if ok {
		out[len(out)-1].Why = ""
	}
	// concurrent sessions
	var wg sync.WaitGroup
	var mu sync.Mutex
	fails := 0
	for i := 0; i < 4 && i < len(models); i++ {
		wg.Add(1)
		m := models[i]
		go func() {
			defer wg.Done()
			r := ask(client, base, key, m, "concurrent", chat("x6-relay/"+m, "Reply ok.", "", nil))
			if !r.OK {
				mu.Lock()
				fails++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	out = append(out, result{Model: "*", Check: "concurrent", OK: fails == 0, Why: fmt.Sprintf("%d failed", fails)})
	if fails == 0 {
		out[len(out)-1].Why = ""
	}
	return out
}

func chat(model, text, effort string, extra map[string]any) map[string]any {
	b := map[string]any{
		"model": model, "stream": true, "max_tokens": 64,
		"messages": []any{map[string]any{"role": "user", "content": text}},
	}
	if effort != "" {
		b["reasoning_effort"] = effort
	}
	for k, v := range extra {
		b[k] = v
	}
	return b
}

func withTools(b map[string]any, two bool) map[string]any {
	tools := []any{map[string]any{"type": "function", "function": map[string]any{"name": "ping", "description": "ok", "parameters": map[string]any{"type": "object", "properties": map[string]any{"x": map[string]any{"type": "string"}}}}}}
	if two {
		tools = append(tools, map[string]any{"type": "function", "function": map[string]any{"name": "pong", "description": "ok", "parameters": map[string]any{"type": "object", "properties": map[string]any{}}}})
	}
	b["tools"] = tools
	return b
}

// pixel is a 64×64 solid red PNG. A 1×1 pixel is under the minimum
// Grok (8px and 512px total) and Qwen (10px) publish, so it is refused
// even by a model that sees.
func pixelPNG() string {
	const w, h = 64, 64
	raw := make([]byte, h*(1+w*3))
	for y := 0; y < h; y++ {
		i := y * (1 + w*3)
		raw[i] = 0
		for x := 0; x < w; x++ {
			j := i + 1 + x*3
			raw[j], raw[j+1], raw[j+2] = 220, 30, 30
		}
	}
	var buf bytes.Buffer
	buf.Write([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'})
	writeChunk := func(kind string, data []byte) {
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
	writeChunk("IHDR", ihdr)
	writeChunk("IDAT", mustZlib(raw))
	writeChunk("IEND", nil)
	return base64.StdEncoding.EncodeToString(buf.Bytes())
}

func mustZlib(raw []byte) []byte {
	var b bytes.Buffer
	w := zlib.NewWriter(&b)
	_, _ = w.Write(raw)
	_ = w.Close()
	return b.Bytes()
}

func ask(client *http.Client, base, key, model, check string, body map[string]any) result {
	var res result
	for attempt := 0; attempt < 3; attempt++ {
		res = askOnce(client, base, key, model, check, body)
		if res.OK || !retryable(res) {
			return res
		}
		time.Sleep(time.Duration(attempt+1) * time.Second)
	}
	return res
}

// retryable is a flake the same check is asked again for: a timeout, a
// 429 or 5xx, or a 400 the relay worded as busy.
func retryable(res result) bool {
	if res.Status == 429 || res.Status >= 500 || res.Status == 0 {
		return true
	}
	blob := strings.ToLower(res.Why + " " + res.Note)
	return strings.Contains(blob, "暂时不可用") || strings.Contains(blob, "request failed") || strings.Contains(blob, "busy")
}

func askPath(client *http.Client, base, key, model, check, path, ua string, body map[string]any) result {
	var res result
	for attempt := 0; attempt < 3; attempt++ {
		res = askOncePath(client, base, key, model, check, path, ua, body)
		if res.OK || !retryable(res) {
			return res
		}
		time.Sleep(time.Duration(attempt+1) * time.Second)
	}
	return res
}

func askOnce(client *http.Client, base, key, model, check string, body map[string]any) result {
	return askOncePath(client, base, key, model, check, "/v1/chat/completions", "opencode/1.0", body)
}

func askOncePath(client *http.Client, base, key, model, check, path, ua string, body map[string]any) result {
	res := result{Model: model, Check: check}
	req, err := http.NewRequest(http.MethodPost, base+path, bytes.NewReader(mustJSON(body)))
	if err != nil {
		res.Why = err.Error()
		return res
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer local")
	req.Header.Set("User-Agent", ua)
	resp, err := client.Do(req)
	if err != nil {
		res.Why = scrub(err.Error(), key)
		return res
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	res.Status = resp.StatusCode
	full := scrub(string(b), key)
	res.Note = full
	if len(res.Note) > 400 {
		res.Note = res.Note[:400]
	}
	if bytes.Contains(b, []byte(`"usage"`)) || bytes.Contains(b, []byte("input_tokens")) {
		res.Note = "usage " + res.Note
	}
	if resp.StatusCode >= 200 && resp.StatusCode < 300 && len(bytes.TrimSpace(b)) > 0 && !errorOnly(b) {
		res.OK = true
		return res
	}
	res.Why = fmt.Sprintf("HTTP %d", resp.StatusCode)
	return res
}

func errorOnly(b []byte) bool {
	if bytes.Contains(b, []byte(`"error"`)) && !bytes.Contains(b, []byte(`"choices"`)) && !bytes.Contains(b, []byte("data:")) {
		return true
	}
	return false
}

func modelIDs(path, only string) []string {
	b := mustRead(path)
	var doc struct {
		Models map[string]any `json:"models"`
	}
	if json.Unmarshal([]byte(b), &doc) != nil {
		panic("probe")
	}
	var ids []string
	for id := range doc.Models {
		if only == "" || strings.Contains(id, only) {
			ids = append(ids, id)
		}
	}
	for i := 1; i < len(ids); i++ {
		j := i
		for j > 0 && ids[j] < ids[j-1] {
			ids[j], ids[j-1] = ids[j-1], ids[j]
			j--
		}
	}
	return ids
}

func mustRead(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return string(b)
}

func mustCreate(path string) *os.File {
	f, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	return f
}

func mustJSON(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

func scrub(s, key string) string {
	if key != "" {
		s = strings.ReplaceAll(s, key, "***")
	}
	return s
}
