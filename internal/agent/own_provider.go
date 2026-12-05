package agent

import (
	"errors"
	"sort"
	"strings"

	"github.com/yetone/magpie/internal/edit"
)

// RemoveOwnProviderTable deletes the Codex [model_providers.<id>] table
// this build wrote, and its child tables. Disconnect leaves the table so
// a thread started on it can still be opened. Uninstall removes it: the
// gateway it names is gone.
func RemoveOwnProviderTable() error {
	var errs []error
	prefix := "model_providers." + magpieID
	for _, a := range All() {
		if a == nil || a.ID != "codex" || a.Path == "" {
			continue
		}
		names, err := edit.TOMLTables(a.Path)
		if err != nil || len(names) == 0 {
			continue
		}
		var ours []string
		for _, n := range names {
			if n == prefix || strings.HasPrefix(n, prefix+".") {
				ours = append(ours, n)
			}
		}
		sort.Slice(ours, func(i, j int) bool { return len(ours[i]) > len(ours[j]) })
		for _, n := range ours {
			if err := edit.DelTOMLTable(a.Path, n); err != nil {
				errs = append(errs, err)
			}
		}
	}
	return errors.Join(errs...)
}
