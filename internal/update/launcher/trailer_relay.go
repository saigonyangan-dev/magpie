//go:build relayonly

package main

func fileMagic() string { return "\x00relay-launcher-com-target" }

func schemePrefix() string { return "relay-launcher:" }

func companionEnv() string { return "RELAY_LAUNCHER_COM=1" }
