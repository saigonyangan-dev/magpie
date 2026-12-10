package settings

// RestoresOnQuit says whether the app puts connected agents back as it
// quits: in Relay Launcher unless turned off, in magpie when turned on.
func (s Settings) RestoresOnQuit() bool {
	if RelayBuild {
		return !s.RelayKeepOnQuit
	}
	return s.RestoreOnQuit
}
