package x6harness

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// File is the session file inside the app's config directory.
const File = "x6-session.json"

// Saved is what an install keeps. DeviceID never changes. The API key is
// written only when the harness returns it (created=true). Access tokens
// are not stored.
type Saved struct {
	DeviceID     string `json:"device_id"`
	Line         string `json:"line"`
	Pinned       bool   `json:"pinned"`
	RefreshToken string `json:"refresh_token,omitempty"`
	APIKey       string `json:"api_key,omitempty"`
	KeyPrefix    string `json:"key_prefix,omitempty"`
	OrgName      string `json:"org_name,omitempty"`
	Balance      money  `json:"balance,omitempty"`
	Currency     string `json:"currency,omitempty"`
	Points       money  `json:"points,omitempty"`
}

// money is a balance or a points count as text. The harness sends it as a
// string or as a JSON number; either one is kept, and a number does not
// make the rest of the session unreadable.
type money string

func (m *money) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		*m = ""
		return nil
	}
	if len(b) > 0 && b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		*m = money(strings.TrimSpace(s))
		return nil
	}
	*m = money(strings.TrimSpace(string(b)))
	return nil
}

// Load reads the session file. A missing file is an empty session, not an
// error. A file that does not parse is an error: it is not treated as empty.
func Load(dir string) (Saved, error) {
	b, err := os.ReadFile(filepath.Join(dir, File))
	if os.IsNotExist(err) {
		return Saved{}, nil
	}
	if err != nil {
		return Saved{}, err
	}
	var s Saved
	if err := json.Unmarshal(b, &s); err != nil {
		return Saved{}, fmt.Errorf("reading the X6 session: %w", err)
	}
	return s, nil
}

// Write stores s with mode 0600. DeviceID is filled once when empty.
func Write(dir string, s Saved) error {
	if s.DeviceID == "" {
		id, err := newUUID()
		if err != nil {
			return err
		}
		s.DeviceID = id
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	path := filepath.Join(dir, File)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// ClearSecrets drops the refresh token and the API key. The device id and
// the chosen line stay.
func ClearSecrets(dir string) (Saved, error) {
	s, err := Load(dir)
	if err != nil {
		return Saved{}, err
	}
	s.RefreshToken, s.APIKey, s.KeyPrefix, s.OrgName = "", "", "", ""
	s.Balance, s.Currency, s.Points = "", "", ""
	if err := Write(dir, s); err != nil {
		return Saved{}, err
	}
	return s, nil
}

func newUUID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:]), nil
}
