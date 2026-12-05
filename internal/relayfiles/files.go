// Package relayfiles keeps a timestamped copy of each file a connect
// changes. Disconnect puts a file back byte for byte when nothing else
// has changed it. A file something else rewrote is left for the agent's
// own disconnect, which takes out only the keys this launcher wrote.
package relayfiles

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/yetone/magpie/internal/settings"
)

type saved struct {
	Path    string `json:"path"`
	Backup  string `json:"backup,omitempty"`
	After   string `json:"after,omitempty"`
	Missing bool   `json:"missing,omitempty"`
	// Removed is a file this launcher renamed away. Restore puts the
	// backup back at Path even though the file is no longer there.
	Removed bool `json:"removed,omitempty"`
}

type record struct {
	Files []saved `json:"files"`
}

// dir is where backups live. Tests replace it.
var dir = func() string { return filepath.Join(settings.Dir(), "relay-backups") }

// Paths are the files a connect may rewrite. Codex's auth.json is
// included so a later disconnect can put the ChatGPT sign-in back; this
// launcher does not replace that sign-in with an API key.
func Paths(id, config string) []string {
	if config == "" {
		return nil
	}
	if st, err := os.Stat(config); err == nil && st.IsDir() {
		return nil
	}
	out := []string{config}
	if id == "zcode" {
		d := filepath.Dir(config)
		out = append(out,
			filepath.Join(d, "provider_config.json"),
			filepath.Join(d, "agents-state.json"),
		)
	}
	if id == "codex" {
		d := filepath.Dir(config)
		out = append(out,
			filepath.Join(d, "auth.json"),
			filepath.Join(d, "magpie-models.json"),
			filepath.Join(d, "magpie-desktop-models.json"),
			filepath.Join(d, "relay-launcher-models.json"),
			filepath.Join(d, "relay-launcher-desktop-models.json"),
		)
	}
	return out
}

// Begin copies each path aside once, before a connect writes. fresh is
// false when a backup from the current connection is already open.
func Begin(id string, paths []string) (fresh bool, err error) {
	if _, err := read(id); err == nil {
		return false, nil
	}
	var rec record
	stamp := time.Now().UTC().Format("20060102T150405.000Z")
	for _, p := range paths {
		if p == "" {
			continue
		}
		st, err := os.Stat(p)
		if err != nil || st.IsDir() {
			rec.Files = append(rec.Files, saved{Path: p, Missing: true})
			continue
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return false, err
		}
		name := id + "-" + stamp + "-" + filepath.Base(p)
		dest := filepath.Join(dir(), name)
		if err := os.MkdirAll(dir(), 0o700); err != nil {
			return false, err
		}
		if err := os.WriteFile(dest, b, 0o600); err != nil {
			return false, err
		}
		rec.Files = append(rec.Files, saved{Path: p, Backup: dest})
	}
	return true, write(id, rec)
}

// Seal records the hash of each file after the connect finished.
func Seal(id string) error {
	rec, err := read(id)
	if err != nil {
		return err
	}
	for i, f := range rec.Files {
		b, err := os.ReadFile(f.Path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return err
		}
		sum := sha256.Sum256(b)
		rec.Files[i].After = hex.EncodeToString(sum[:])
	}
	return write(id, rec)
}

// Restore puts back every file that still matches what the connect wrote.
// full is true when every file was put back, or there was nothing to put
// back. A file that no longer matches is left as it is.
func Restore(id string) (full bool, err error) {
	rec, err := read(id)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	full = true
	for _, f := range rec.Files {
		if f.Removed {
			if _, err := os.Stat(f.Path); err == nil {
				continue
			}
			if f.Backup == "" {
				full = false
				continue
			}
			orig, err := os.ReadFile(f.Backup)
			if err != nil {
				return false, err
			}
			if err := os.MkdirAll(filepath.Dir(f.Path), 0o700); err != nil {
				return false, err
			}
			if err := os.WriteFile(f.Path, orig, 0o600); err != nil {
				return false, err
			}
			continue
		}
		b, rerr := os.ReadFile(f.Path)
		same := false
		if os.IsNotExist(rerr) {
			same = f.After == "" && f.Missing
		} else if rerr != nil {
			return false, rerr
		} else {
			sum := sha256.Sum256(b)
			same = hex.EncodeToString(sum[:]) == f.After
		}
		if !same {
			full = false
			continue
		}
		if f.Missing {
			if f.After != "" {
				if err := os.Remove(f.Path); err != nil && !os.IsNotExist(err) {
					return false, err
				}
			}
			continue
		}
		orig, err := os.ReadFile(f.Backup)
		if err != nil {
			return false, err
		}
		if err := os.WriteFile(f.Path, orig, 0o600); err != nil {
			return false, err
		}
	}
	if err := os.Remove(path(id)); err != nil && !os.IsNotExist(err) {
		return full, err
	}
	return full, nil
}

// Abort puts the backups back and drops the record. A connect that failed
// uses it so a half-written file does not stay.
func Abort(id string) error {
	rec, err := read(id)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, f := range rec.Files {
		if f.Missing {
			_ = os.Remove(f.Path)
			continue
		}
		if f.Backup == "" {
			continue
		}
		b, err := os.ReadFile(f.Backup)
		if err != nil {
			return err
		}
		if err := os.WriteFile(f.Path, b, 0o600); err != nil {
			return err
		}
	}
	return os.Remove(path(id))
}

// AdoptRename records that oldPath was renamed to newPath after the
// backup was taken. Restore puts the backup back at oldPath and, when
// newPath was absent at connect, removes it again. No record is not an
// error: nothing was connected through this launcher yet.
func AdoptRename(id, oldPath, newPath string) error {
	rec, err := read(id)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for i, f := range rec.Files {
		if f.Path == oldPath {
			rec.Files[i].Removed = true
		}
	}
	found := false
	for i, f := range rec.Files {
		if f.Path != newPath {
			continue
		}
		found = true
		rec.Files[i].Missing = true
		if b, err := os.ReadFile(newPath); err == nil {
			sum := sha256.Sum256(b)
			rec.Files[i].After = hex.EncodeToString(sum[:])
		}
	}
	if !found {
		s := saved{Path: newPath, Missing: true}
		if b, err := os.ReadFile(newPath); err == nil {
			sum := sha256.Sum256(b)
			s.After = hex.EncodeToString(sum[:])
		}
		rec.Files = append(rec.Files, s)
	}
	for i, f := range rec.Files {
		if f.Removed || f.Path == newPath {
			continue
		}
		b, err := os.ReadFile(f.Path)
		if err != nil {
			continue
		}
		sum := sha256.Sum256(b)
		rec.Files[i].After = hex.EncodeToString(sum[:])
	}
	return write(id, rec)
}

func path(id string) string { return filepath.Join(dir(), id+".json") }

func read(id string) (record, error) {
	var rec record
	b, err := os.ReadFile(path(id))
	if err != nil {
		return rec, err
	}
	err = json.Unmarshal(b, &rec)
	return rec, err
}

func write(id string, rec record) error {
	if err := os.MkdirAll(dir(), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path(id), append(b, '\n'), 0o600)
}
