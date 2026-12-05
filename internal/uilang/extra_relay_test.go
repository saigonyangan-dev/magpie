//go:build relayonly

package uilang

import "testing"

func TestRelayFollowsChineseOrEnglish(t *testing.T) {
	for _, c := range []struct{ sys, want string }{
		{"zh-CN", "zh"},
		{"zh-Hans-CN", "zh"},
		{"zh_CN.UTF-8", "zh"},
		{"zh-TW", "zh-TW"},
		{"zh-HK", "zh-TW"},
		{"zh-Hant-TW", "zh-TW"},
		{"ja-JP", "en"},
		{"de-DE", "en"},
		{"fr-FR", "en"},
		{"en-US", "en"},
	} {
		if got := Pick("system", func() string { return c.sys }); got != c.want {
			t.Errorf("system %q → %s, want %s", c.sys, got, c.want)
		}
	}
	if got := Pick("zh", func() string { return "en-US" }); got != "zh" {
		t.Fatalf("override zh = %s", got)
	}
	if got := Pick("en", func() string { return "zh-CN" }); got != "en" {
		t.Fatalf("override en = %s", got)
	}
	if got := Pick("zh-TW", func() string { return "en-US" }); got != "zh-TW" {
		t.Fatalf("override zh-TW = %s", got)
	}
}
