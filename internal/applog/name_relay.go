//go:build relayonly

package applog

// startedName is the first word of the startup line. Customers read the
// log; it names this program, not the upstream project.
func startedName() string { return "Relay Launcher" }
