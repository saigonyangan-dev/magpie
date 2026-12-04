// Command relay-rules packs and signs the rules document.
//
// The private key is a file the publisher keeps. This command never
// looks for a key inside the repository.
//
//	go run ./cmd/relay-rules pack -key <private-key-file> -revision 2026-12-04.1
package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: relay-rules pack -key <file> -revision <label>")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "keygen":
		os.Exit(keygen(os.Args[2:]))
	case "pack":
		os.Exit(pack(os.Args[2:]))
	default:
		fmt.Fprintln(os.Stderr, "unknown command")
		os.Exit(2)
	}
}

func keygen(args []string) int {
	fs := flag.NewFlagSet("keygen", flag.ExitOnError)
	out := fs.String("out", "", "where to write the private key")
	pub := fs.String("pub", "", "where to write the public key")
	fs.Parse(args)
	if *out == "" || *pub == "" {
		fmt.Fprintln(os.Stderr, "keygen needs -out and -pub")
		return 2
	}
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if err := os.WriteFile(*out, priv, 0o600); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if err := os.WriteFile(*pub, priv.Public().(ed25519.PublicKey), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Printf("wrote the private key to %s and the public key to %s\n", *out, *pub)
	return 0
}

func pack(args []string) int {
	fs := flag.NewFlagSet("pack", flag.ExitOnError)
	keyPath := fs.String("key", "", "ed25519 private key file (64 raw bytes)")
	revision := fs.String("revision", "", "revision label")
	root := fs.String("root", ".", "repository root")
	fs.Parse(args)
	if *keyPath == "" || *revision == "" {
		fmt.Fprintln(os.Stderr, "pack needs -key and -revision")
		return 2
	}
	priv, err := os.ReadFile(*keyPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if len(priv) != ed25519.PrivateKeySize {
		fmt.Fprintf(os.Stderr, "private key is %d bytes, want %d\n", len(priv), ed25519.PrivateKeySize)
		return 1
	}
	rules, err := readRaw(filepath.Join(*root, "internal/caps/rules.json"), "rules")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	agents, err := os.ReadFile(filepath.Join(*root, "internal/caps/agents.json"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	overrides, err := os.ReadFile(filepath.Join(*root, "internal/caps/overrides.json"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	doc, err := json.MarshalIndent(struct {
		Schema    int             `json:"schema"`
		Revision  string          `json:"revision"`
		Rules     json.RawMessage `json:"rules"`
		Agents    json.RawMessage `json:"agents"`
		Overrides json.RawMessage `json:"overrides"`
	}{Schema: 1, Revision: *revision, Rules: compact(rules), Agents: compact(agents), Overrides: compact(overrides)}, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	doc = append(doc, '\n')
	sig := ed25519.Sign(ed25519.PrivateKey(priv), doc)
	text := base64.StdEncoding.EncodeToString(sig) + "\n"
	outs := []string{
		filepath.Join(*root, "rules"),
		filepath.Join(*root, "internal/caps/bundled"),
	}
	for _, dir := range outs {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if err := os.WriteFile(filepath.Join(dir, "relay-rules.json"), doc, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if err := os.WriteFile(filepath.Join(dir, "relay-rules.json.sig"), []byte(text), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
	}
	fmt.Printf("signed %s schema 1 revision %s\n", filepath.Join(*root, "rules/relay-rules.json"), *revision)
	return 0
}

func readRaw(path, key string) (json.RawMessage, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var wrap map[string]json.RawMessage
	if err := json.Unmarshal(b, &wrap); err != nil {
		return nil, err
	}
	raw := wrap[key]
	if len(raw) == 0 {
		return nil, fmt.Errorf("%s has no %s", path, key)
	}
	return raw, nil
}

func compact(b []byte) json.RawMessage {
	var buf bytes.Buffer
	if json.Compact(&buf, b) != nil {
		return b
	}
	return buf.Bytes()
}
