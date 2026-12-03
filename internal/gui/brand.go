//go:build !relayonly

package gui

// productName is the name the window, the tray and the page show.
// A customer build (the relayonly tag) says Relay Launcher instead.
func productName() string { return "magpie" }

// updatesOff is whether this build never asks magpie's update feed.
func updatesOff() bool { return false }
