//go:build windows

package relayupdate

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

// apply starts the downloaded setup silently over the folder this program
// runs from. /UPDATE has setup wait for this process to let go of
// RelayLauncher.exe, keep the shortcuts the user has, and start the new
// version when it is done. /D must come last and is not quoted.
func apply(setup string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if r, err := filepath.EvalSymlinks(exe); err == nil {
		exe = r
	}
	dir := filepath.Dir(exe)
	cmd := exec.Command(setup)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CmdLine:       `"` + setup + `" /S /UPDATE /D=` + dir,
		CreationFlags: 0x00000008 | 0x00000200, // DETACHED_PROCESS | CREATE_NEW_PROCESS_GROUP
		HideWindow:    true,
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
