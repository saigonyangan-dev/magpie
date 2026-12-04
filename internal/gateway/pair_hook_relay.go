//go:build relayonly

package gateway

import (
	"context"

	"github.com/yetone/magpie/internal/caps"
	"github.com/yetone/magpie/internal/settings"
)

func init() {
	adaptPair = caps.Adapt
	keepRules = func(ctx context.Context) {
		caps.Start(ctx, settings.Dir())
	}
}
