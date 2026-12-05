package agent

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/yetone/magpie/internal/edit"
	"github.com/yetone/magpie/internal/settings"
)

// Codex fast mode is Codex's own switch, not one we invented.
// learn.chatgpt.com/docs/config-file/config-reference (read 2026-12-04):
// features.fast_mode enables the Fast control, and service_tier "fast"
// is the tier a new turn asks for. Both are written, and the values that
// were there are put back when fast mode is turned off or Codex is
// disconnected.

type codexFastStash struct {
	Tier       string `json:"tier"`
	HadTier    bool   `json:"hadTier"`
	Feature    string `json:"feature"`
	HadFeature bool   `json:"hadFeature"`
}

// codexFastFile is where the previous values are kept. Tests replace it.
var codexFastFile = func() string {
	return filepath.Join(settings.Dir(), "codex-fast.json")
}

// CodexFastOn reports whether Codex's config asks new turns for the fast tier.
func CodexFastOn(path string) bool {
	v, ok := edit.GetTOMLTop(path, "service_tier")
	return ok && v == "fast"
}

// SetCodexFast turns Codex's fast tier on or off and remembers what was
// there, so a later off puts those values back.
func SetCodexFast(path string, on bool) error {
	if path == "" {
		return os.ErrNotExist
	}
	if on {
		if _, err := os.Stat(codexFastFile()); err != nil {
			st := codexFastStash{}
			if v, ok := edit.GetTOMLTop(path, "service_tier"); ok {
				st.Tier, st.HadTier = v, true
			}
			if v, ok := edit.GetTOML(path, "features.fast_mode"); ok {
				st.Feature, st.HadFeature = v, true
			}
			if err := writeCodexFast(st); err != nil {
				return err
			}
		}
		if err := edit.SetTOMLTop(path, edit.KV{Path: "service_tier", Value: "fast"}); err != nil {
			return err
		}
		return edit.SetTOMLKey(path, "features", "fast_mode", true)
	}
	return RestoreCodexFast(path)
}

// RestoreCodexFast puts back the service_tier and features.fast_mode that
// were in the file before SetCodexFast turned fast mode on. With nothing
// saved it leaves the file alone.
func RestoreCodexFast(path string) error {
	b, err := os.ReadFile(codexFastFile())
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var st codexFastStash
	if err := json.Unmarshal(b, &st); err != nil {
		return err
	}
	if st.HadTier {
		if err := edit.SetTOMLTop(path, edit.KV{Path: "service_tier", Value: st.Tier}); err != nil {
			return err
		}
	} else if err := edit.DelTOMLTop(path, "service_tier"); err != nil {
		return err
	}
	if st.HadFeature {
		on := st.Feature == "true"
		if err := edit.SetTOMLKey(path, "features", "fast_mode", on); err != nil {
			return err
		}
	} else if err := edit.DelTOMLKey(path, "features", "fast_mode"); err != nil {
		return err
	}
	return os.Remove(codexFastFile())
}

func writeCodexFast(st codexFastStash) error {
	b, err := json.Marshal(st)
	if err != nil {
		return err
	}
	p := codexFastFile()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, append(b, '\n'), 0o600)
}
