//go:build !windows && !darwin

package relayupdate

import "errors"

func apply(string) error { return errors.New("this system updates by hand") }
