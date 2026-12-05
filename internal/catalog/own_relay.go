//go:build relayonly

package catalog

func ownVia() string { return "via Relay Launcher" }

func ownTag() string { return "+relay-launcher-" }
