//go:build !relayonly

package uilang

import "strings"

// extraSystem is Japanese and German, which stock magpie speaks when the
// system does. A relay build does not: only Chinese and English.
func extraSystem(sys string) (string, bool) {
	switch {
	case strings.HasPrefix(sys, "ja"):
		return "ja", true
	case strings.HasPrefix(sys, "de"):
		return "de", true
	}
	return "", false
}
