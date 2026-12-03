//go:build relayonly

package provider

// exposesEveryModel is the X6 relay in a relay build. Its list is every
// model the key can call, so with nothing picked the agents are offered
// the whole list rather than the first manyModels.
func (p Provider) exposesEveryModel() bool {
	return p.ID == "x6-relay" || p.Preset == "x6-relay"
}
