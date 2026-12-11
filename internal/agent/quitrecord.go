package agent

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/yetone/magpie/internal/settings"
)

// QuitRecord is what Relay Launcher's quit leaves for its next start:
// when the quit put the agents back, and whether Codex's fast mode was on
// then (the quit turns it off with the rest of Codex's config, and the
// start turns it on again once Codex is connected again).
type QuitRecord struct {
	At        time.Time `json:"at"`
	CodexFast bool      `json:"codexFast,omitempty"`
}

// quitRecordFile is where it is kept. Tests replace it.
var quitRecordFile = func() string {
	return filepath.Join(settings.Dir(), "relay-quit.json")
}

// SaveQuitRecord writes r for the next start.
func SaveQuitRecord(r QuitRecord) error {
	b, err := json.Marshal(r)
	if err != nil {
		return err
	}
	p := quitRecordFile()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, append(b, '\n'), 0o600)
}

// TakeQuitRecord reads the record the last quit left and removes it, so
// it is used by one start only; ok is false when there is none (a first
// start, or after a crash).
func TakeQuitRecord() (r QuitRecord, ok bool) {
	p := quitRecordFile()
	b, err := os.ReadFile(p)
	if err != nil {
		return QuitRecord{}, false
	}
	_ = os.Remove(p)
	if json.Unmarshal(b, &r) != nil || r.At.IsZero() {
		return QuitRecord{}, false
	}
	return r, true
}
