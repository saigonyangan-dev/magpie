//go:build relayonly

package agent

// magpieID is the provider id this build writes into agent configs. It is
// not "magpie", so an upstream magpie on the same machine does not treat
// this wiring as its own, and disconnecting one does not restore the other.
const magpieID = "relay-launcher"

func productWord() string { return "Relay Launcher" }

func commandName() string { return "RelayLauncher" }

func actorHeader() string { return "relay-launcher" }

// relayBuild says this is Relay Launcher's build.
const relayBuild = true
