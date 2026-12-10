package x6harness

import "fmt"

// Action is what the desktop does with a harness error code.
type Action string

const (
	ActionFixRedirect Action = "fix-redirect"
	ActionFixPKCE     Action = "fix-pkce"
	ActionReauthorize Action = "reauthorize"
	ActionBadInput    Action = "bad-input"
	ActionLogin       Action = "login"
	ActionRefresh     Action = "refresh"
	ActionBackoff     Action = "backoff"
	ActionRetry       Action = "retry"
	ActionNoProject   Action = "no-project"
	ActionShow        Action = "show"
)

// Handle maps a harness code to the desktop action. HTTP status is not
// the branch: the JSON code is.
func Handle(code string) Action {
	switch code {
	case "harness.invalid_redirect_uri":
		return ActionFixRedirect
	case "harness.pkce_mismatch":
		return ActionFixPKCE
	case "harness.authorize_request_expired", "harness.code_invalid":
		return ActionReauthorize
	case "harness.invalid_input":
		return ActionBadInput
	case "harness.session_revoked":
		return ActionLogin
	case "common.unauthenticated":
		return ActionRefresh
	case "common.too_many_requests":
		return ActionBackoff
	case "common.upstream_unavailable":
		return ActionRetry
	case "tenant.no_project_available":
		return ActionNoProject
	default:
		return ActionShow
	}
}

// Error is a harness envelope failure.
type Error struct {
	Code    string
	Message string
	HTTP    int
}

func (e *Error) Error() string {
	if e.Message != "" {
		return e.Message
	}
	if e.Code != "" {
		return e.Code
	}
	return fmt.Sprintf("harness http %d", e.HTTP)
}

func (e *Error) Action() Action { return Handle(e.Code) }
