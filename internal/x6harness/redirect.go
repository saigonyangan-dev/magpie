package x6harness

import (
	"fmt"
	"net/url"
)

// CallbackPath is the loopback path X6 desktop uses.
const CallbackPath = "/x6/oauth/callback"

// CheckRedirect reports whether raw is a loopback URI the harness accepts.
// The host is only 127.0.0.1 or ::1. localhost, https, a query, a fragment,
// and an empty path are refused.
func CheckRedirect(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "http" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return fmt.Errorf("harness.invalid_redirect_uri")
	}
	host := u.Hostname()
	if host != "127.0.0.1" && host != "::1" {
		return fmt.Errorf("harness.invalid_redirect_uri")
	}
	if u.Path == "" || u.Path == "/" {
		return fmt.Errorf("harness.invalid_redirect_uri")
	}
	return nil
}
