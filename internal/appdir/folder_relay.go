//go:build relayonly

package appdir

// folderName is where a relay build keeps its own files, apart from an
// upstream magpie on the same machine. Nothing is read from magpie's folder.
func folderName() string { return "relay-launcher" }
