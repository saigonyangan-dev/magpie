package agent

import (
	"bytes"
	"os"
	"path/filepath"

	"github.com/yetone/magpie/internal/edit"
	"github.com/yetone/magpie/internal/relayfiles"
)

// migrateCodexCatalog renames a catalog this build used to call
// magpie-models.json. A relay install already connected keeps that name in
// config.toml until the next time Codex is loaded. The bytes of the
// pre-connect file stay in the uninstall backup; AdoptRename tells restore
// to put that file back and to remove the renamed one.
func migrateCodexCatalog(dir string) {
	if magpieID == "magpie" || dir == "" {
		return
	}
	config := filepath.Join(dir, "config.toml")
	migrateCodexFile(dir, config, "magpie-models.json", codexModelsFile())
	migrateCodexFile(dir, config, "magpie-desktop-models.json", codexDesktopModelsFile())
}

func migrateCodexFile(dir, config, oldName, newName string) {
	if oldName == newName {
		return
	}
	oldPath, newPath := filepath.Join(dir, oldName), filepath.Join(dir, newName)
	if st, err := os.Stat(oldPath); err == nil && st.Mode().IsRegular() {
		if _, err := os.Stat(newPath); os.IsNotExist(err) {
			_ = os.Rename(oldPath, newPath)
		}
	}
	if b, err := os.ReadFile(config); err == nil && bytes.Contains(b, []byte(oldName)) {
		nb := bytes.ReplaceAll(b, []byte(oldName), []byte(newName))
		if !bytes.Equal(nb, b) {
			_ = edit.WriteAtomic(config, nb)
		}
	}
	_ = relayfiles.AdoptRename("codex", oldPath, newPath)
}
