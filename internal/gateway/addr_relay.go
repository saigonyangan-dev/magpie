//go:build relayonly

package gateway

const DefaultAddr = "127.0.0.1:3426"

// Token is not "magpie", so a config this build writes is not the other
// app's, and the two gateways do not accept each other's bearer.
const Token = "relay-launcher"
