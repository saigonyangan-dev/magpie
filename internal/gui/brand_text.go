package gui

import "strings"

// productText is s with the app's name in place of the word magpie, for
// a customer build. A build without that name is unchanged, and so are
// the tests that expect the word magpie.
// appDescription is the sentence the system shows under the app's name.
func appDescription() string {
	if productName() == "magpie" {
		return "one place to pick every agent's model"
	}
	return "one key, every model"
}

func productText(s string) string {
	name := productName()
	if name == "magpie" || !strings.Contains(s, "magpie") {
		return s
	}
	return strings.ReplaceAll(s, "magpie", name)
}
