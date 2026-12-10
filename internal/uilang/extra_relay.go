//go:build relayonly

package uilang

// extraSystem is empty: Relay Launcher follows Windows only for Chinese.
// Any zh-* tag is Simplified or Traditional above. Every other system
// language is English. A saved zh, zh-TW or en setting still wins.
func extraSystem(string) (string, bool) { return "", false }
