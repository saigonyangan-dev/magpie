//go:build !relayonly

package agent

// magpieID is the provider id agents know the gateway by.
const magpieID = "magpie"

func productWord() string { return "magpie" }

func commandName() string { return "magpie" }

func actorHeader() string { return "magpie" }

// relayBuild says this is Relay Launcher's build.
const relayBuild = false
