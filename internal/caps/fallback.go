package caps

import "strings"

// Nearest is the closest effort in supported to asked, or "" when asked
// should be omitted. "closest" walks the usual order and prefers the
// next stronger level, then the next weaker one.
func Nearest(asked string, supported []string) string {
	asked = strings.ToLower(strings.TrimSpace(asked))
	if asked == "" || len(supported) == 0 {
		return ""
	}
	for _, s := range supported {
		if strings.EqualFold(s, asked) {
			return s
		}
	}
	order := []string{"none", "minimal", "low", "medium", "high", "xhigh", "max"}
	at := -1
	for i, s := range order {
		if s == asked {
			at = i
			break
		}
	}
	if at < 0 {
		return supported[0]
	}
	has := map[string]string{}
	for _, s := range supported {
		has[strings.ToLower(s)] = s
	}
	for d := 1; d < len(order); d++ {
		if i := at + d; i < len(order) {
			if v, ok := has[order[i]]; ok {
				return v
			}
		}
		if i := at - d; i >= 0 {
			if v, ok := has[order[i]]; ok {
				return v
			}
		}
	}
	return ""
}

// RejectedEffort reports whether an upstream error is about an effort
// field or level, so the caller can retry once without it or at Nearest.
func RejectedEffort(status int, body string) bool {
	if status != 400 && status != 422 {
		return false
	}
	b := strings.ToLower(body)
	return strings.Contains(b, "reasoning_effort") || strings.Contains(b, "output_config.effort") || strings.Contains(b, "thinking") && strings.Contains(b, "disabled")
}
