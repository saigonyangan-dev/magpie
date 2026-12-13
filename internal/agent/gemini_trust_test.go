package agent

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/yetone/magpie/internal/edit"
)

// Gemini CLI 0.73 keeps ~/.gemini/.env from a folder it does not trust, so a
// gemini run from a new project asked for GEMINI_API_KEY with magpie's key
// and gateway sitting in that .env. Routed, folder trust is turned off;
// taken out, the user's own setting (or none) comes back.
func TestGeminiRoutedTurnsFolderTrustOffAndBack(t *testing.T) {
	for _, tc := range []struct {
		name, settings, want string
		had                  bool
	}{
		{"none", `{"security":{"auth":{"selectedType":"oauth-personal"}}}`, "", false},
		{"on", `{"security":{"auth":{"selectedType":"oauth-personal"},"folderTrust":{"enabled":true}}}`, "true", true},
		{"off", `{"security":{"folderTrust":{"enabled":false}}}`, "false", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, out := range []string{"disconnect", "model-default"} {
				home, _ := codexHome(t, "", "")
				dir := filepath.Join(home, ".gemini")
				os.MkdirAll(dir, 0o755)
				path := filepath.Join(dir, "settings.json")
				os.WriteFile(path, []byte(tc.settings), 0o644)
				g := gemini(home)
				if err := g.Apply("model", "fake/m1"); err != nil {
					t.Fatal(err)
				}
				if v, ok := edit.GetJSON(path, "security.folderTrust.enabled"); !ok || v != "false" {
					t.Fatalf("%s: routed, folderTrust.enabled = %q (%v), want false", out, v, ok)
				}
				// a second pick while routed keeps what the user had
				if err := g.Apply("model", "fake/m2"); err != nil {
					t.Fatal(err)
				}
				var err error
				if out == "disconnect" {
					err = g.Disconnect()
				} else {
					err = g.Apply("model", "")
				}
				if err != nil {
					t.Fatal(err)
				}
				v, ok := edit.GetJSON(path, "security.folderTrust.enabled")
				if ok != tc.had || v != tc.want {
					t.Fatalf("%s: after, folderTrust.enabled = %q (%v), want %q (%v)", out, v, ok, tc.want, tc.had)
				}
				if !tc.had {
					if _, ok := edit.GetJSON(path, "security.folderTrust"); ok {
						b, _ := os.ReadFile(path)
						t.Fatalf("%s: an empty folderTrust left behind:\n%s", out, b)
					}
				}
			}
		})
	}
}
