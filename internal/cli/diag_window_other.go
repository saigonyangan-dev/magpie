//go:build !windows

package cli

import "errors"

func diagWindow(string) error {
	return errors.New("--diag-window is only for the Windows app")
}
