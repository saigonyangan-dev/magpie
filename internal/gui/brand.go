//go:build !relayonly

package gui

// productName is the name the window, the tray and the page show.
// A customer build (the relayonly tag) says Relay Launcher instead.
func productName() string { return "magpie" }

// updatesOff is whether this build never asks magpie's update feed.
func updatesOff() bool { return false }

// relayTrayClickRestores is false for stock magpie: a tray click opens the
// panel, and a double-click on Windows opens the window.
func relayTrayClickRestores() bool { return false }
