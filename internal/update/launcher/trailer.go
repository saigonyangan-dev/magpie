//go:build !relayonly

package main

// magic ends the file; the app's name is just before it, after a NUL.
const magic = "\x00magpie-com-target"

func fileMagic() string { return magic }

func schemePrefix() string { return "magpie:" }

func companionEnv() string { return "MAGPIE_COM=1" }
