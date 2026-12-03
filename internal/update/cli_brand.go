//go:build !relayonly

package update

import "runtime"

func cliFileNames() []string {
	if runtime.GOOS == "windows" {
		return []string{"magpie.com", "magpie.exe", "magpie.cmd", "magpie.bat"}
	}
	return []string{"magpie"}
}

const shimName = "magpie.cmd"

func shimBody(name string) string {
	return "@echo off\r\nrem added by magpie (Settings > Command line): the magpie command runs " + name + " in this folder\r\n\"%~dp0" + name + "\" %*\r\n"
}
