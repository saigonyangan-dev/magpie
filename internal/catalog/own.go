//go:build !relayonly

package catalog

func ownVia() string { return "via magpie" }

func ownTag() string { return "+magpie-" }
