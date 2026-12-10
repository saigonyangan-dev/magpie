//go:build !relayonly

package provider

// exposesEveryModel is false outside a relay build: with nothing picked,
// ExposedOf still serves the first manyModels of the vendor's list.
func (p Provider) exposesEveryModel() bool { return false }
