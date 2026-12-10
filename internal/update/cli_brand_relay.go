//go:build relayonly

package update

import "runtime"

func cliFileNames() []string {
	if runtime.GOOS == "windows" {
		return []string{"RelayLauncher.com", "RelayLauncher.exe", "RelayLauncher.cmd"}
	}
	return []string{"RelayLauncher"}
}

const shimName = "RelayLauncher.cmd"

func shimBody(name string) string {
	return "@echo off\r\nrem added by Relay Launcher (Settings > Command line): RelayLauncher runs " + name + " in this folder\r\n\"%~dp0" + name + "\" %*\r\n"
}
