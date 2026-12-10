//go:build relayonly

package catalog

import "github.com/yetone/magpie/internal/caps"

func init() {
	hiddenModel = caps.Hidden
}
