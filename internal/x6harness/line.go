// Package x6harness is Relay Launcher's sign-in to the X6 desktop Harness
// API. A line's three hosts are used together: the harness that issues
// tokens, the console the browser authorizes on, and the data plane the
// API key calls.
package x6harness

import "fmt"

// Line is one production pair. Domains on a line are not mixed.
type Line struct {
	ID        string // cn or global
	Harness   string // https://harness-api...
	Console   string // https://console... the authorize page, not client-api
	Data      string // https://api... OpenAI base is Data+"/v1"; Anthropic is Data
	UsagePage string // client-api usage policies, not the authorize host
}

// CN is the default line. Global is the other production line.
var (
	CN = Line{
		ID: "cn", Harness: "https://harness-api.x6.ai", Console: "https://console.x6.ai",
		Data: "https://api.x6.ai", UsagePage: "https://client-api.x6.ai/usage-policies",
	}
	Global = Line{
		ID: "global", Harness: "https://harness-api.x6pro.io", Console: "https://console.x6pro.io",
		Data: "https://api.x6pro.io", UsagePage: "https://client-api.x6pro.io/usage-policies",
	}
)

// LineByID returns the production line id names. "" is the default, cn.
func LineByID(id string) (Line, error) {
	switch id {
	case "", "cn":
		return CN, nil
	case "global":
		return Global, nil
	case "auto":
		return Line{ID: "auto"}, nil
	default:
		return Line{}, fmt.Errorf("unknown X6 line %q", id)
	}
}

// OpenAIBase is the OpenAI-compatible base URL for this line.
func (l Line) OpenAIBase() string { return l.Data + "/v1" }

// AuthorizeURL is where the system browser is sent.
func (l Line) AuthorizeURL() string { return l.Harness + "/harness/v1/auth/authorize" }
