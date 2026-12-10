//go:build !relayonly

package gateway

import "github.com/yetone/magpie/internal/provider"

// effortVariants is empty: Claude Desktop's own effort control is the
// picker, and each model is one row (claudeLooking).
func effortVariants(provider.Entry) []string { return nil }
