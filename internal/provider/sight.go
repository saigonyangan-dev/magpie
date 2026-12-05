package provider

// AgentImages is whether an agent's model list says e takes images.
// described is a vision model standing in for one that cannot see
// (provider.Described): agents are then told it takes images, so they
// send the picture for that model to describe. A relay build leaves a
// model whose own list said text-only as text-only.
func AgentImages(e Entry, described bool) bool {
	if relayKeepsExplicitSight() && e.ImageInput != nil && !*e.ImageInput {
		return false
	}
	return e.Images || described
}

// AgentImageInput is AgentImages' explicit answer.
func AgentImageInput(e Entry, described bool) *bool {
	if relayKeepsExplicitSight() && e.ImageInput != nil && !*e.ImageInput {
		return e.ImageInput
	}
	if described && !e.Images {
		yes := true
		return &yes
	}
	return e.ImageInput
}

// ForcesAdaptive reports whether a served model's list said it thinks
// adaptively only (force_adaptive_thinking).
func ForcesAdaptive(model string) bool {
	if model == "" {
		return false
	}
	cat := Served()
	for i := range cat {
		e := &cat[i]
		if e.ForceAdaptive && (e.Model == model || e.ID == model) {
			return true
		}
	}
	return false
}
