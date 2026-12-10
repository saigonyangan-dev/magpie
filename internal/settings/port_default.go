//go:build !relayonly

package settings

// DefaultPort is the gateway's port unless Settings or MAGPIE_ADDR say
// another.
const DefaultPort = 3425

func gatewayAddrEnv() string { return "MAGPIE_ADDR" }
