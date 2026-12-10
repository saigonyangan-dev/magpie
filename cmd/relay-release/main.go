// Command relay-release writes and signs Relay Launcher's update manifest
// (relay/update.json and relay/update.json.sig), which installed copies
// read to update themselves (internal/relayupdate).
//
//	go run ./cmd/relay-release -key <private-key-file> -version 0.1.25 \
//	  -tag relay-v0.1.25 -windows dist/RelayLauncher-Setup.exe \
//	  -darwin dist/RelayLauncher-macos.zip -notes-zh "…" -notes-en "…"
//
// The private key is a file the publisher keeps; it is never in the
// repository.
package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/yetone/magpie/internal/relayupdate"
)

const downloads = "https://github.com/saigonyangan-dev/magpie/releases/download/"

func main() {
	key := flag.String("key", "", "ed25519 private key file (64 raw bytes)")
	ver := flag.String("version", "", "version, for example 0.1.25")
	tag := flag.String("tag", "", "release tag, for example relay-v0.1.25")
	win := flag.String("windows", "", "Windows setup file")
	mac := flag.String("darwin", "", "macOS zip file")
	zh := flag.String("notes-zh", "", "release notes, Chinese")
	en := flag.String("notes-en", "", "release notes, English")
	mirror := flag.String("mirror", "", "optional second download base, ending in /")
	out := flag.String("out", "relay/update.json", "manifest path")
	flag.Parse()
	if *key == "" || *ver == "" || *tag == "" || (*win == "" && *mac == "") {
		fmt.Fprintln(os.Stderr, "need -key, -version, -tag and at least one of -windows / -darwin")
		os.Exit(2)
	}
	priv, err := os.ReadFile(*key)
	if err != nil || len(priv) != ed25519.PrivateKeySize {
		fmt.Fprintln(os.Stderr, "the private key is not readable or not 64 bytes")
		os.Exit(1)
	}
	m := relayupdate.Manifest{Schema: relayupdate.Schema, Version: *ver, Tag: *tag, Date: time.Now().UTC().Format("2006-01-02"), Assets: map[string]relayupdate.Asset{}}
	if *zh != "" || *en != "" {
		m.Notes = map[string]string{}
		if *zh != "" {
			m.Notes["zh"] = *zh
		}
		if *en != "" {
			m.Notes["en"] = *en
		}
	}
	for plat, path := range map[string]string{"windows": *win, "darwin": *mac} {
		if path == "" {
			continue
		}
		a, err := asset(path, *tag, *mirror)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		m.Assets[plat] = a
	}
	body, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	body = append(body, '\n')
	sig := base64.StdEncoding.EncodeToString(ed25519.Sign(ed25519.PrivateKey(priv), body))
	pub := ed25519.PrivateKey(priv).Public().(ed25519.PublicKey)
	if _, err := relayupdate.Verify(body, []byte(sig), pub); err != nil {
		fmt.Fprintln(os.Stderr, "self-check:", err)
		os.Exit(1)
	}
	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := os.WriteFile(*out, body, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := os.WriteFile(*out+".sig", []byte(sig+"\n"), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("wrote %s and %s.sig for %s\n", *out, *out, *ver)
}

func asset(path, tag, mirror string) (relayupdate.Asset, error) {
	f, err := os.Open(path)
	if err != nil {
		return relayupdate.Asset{}, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return relayupdate.Asset{}, err
	}
	name := filepath.Base(path)
	urls := []string{downloads + tag + "/" + name}
	if mirror != "" {
		urls = append(urls, mirror+name)
	}
	return relayupdate.Asset{Name: name, Size: n, SHA256: hex.EncodeToString(h.Sum(nil)), URLs: urls}, nil
}
