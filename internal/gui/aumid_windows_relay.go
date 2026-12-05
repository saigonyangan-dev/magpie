//go:build windows && relayonly

package gui

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

func init() {
	proc := windows.NewLazySystemDLL("shell32.dll").NewProc("SetCurrentProcessExplicitAppUserModelID")
	id, err := windows.UTF16PtrFromString("x6.ai.RelayLauncher")
	if err != nil {
		return
	}
	_, _, _ = proc.Call(uintptr(unsafe.Pointer(id)))
}
