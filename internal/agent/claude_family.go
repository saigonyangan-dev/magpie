//go:build !relayonly

package agent

import "github.com/yetone/magpie/internal/catalog"

func relayFamilyModel(tier string) string { return pickFamily(tier, nil) }

func pickFamily(string, []catalog.Model) string { return "" }
