package catalog

// hiddenModel reports a model the signed rules tell the launcher to
// leave out of every list. The relay build points it at caps.Hidden.
// A stock build keeps every row the vendor listed.
var hiddenModel = func(string) bool { return false }

func dropHidden(ms []Model) []Model {
	if len(ms) == 0 {
		return ms
	}
	out := make([]Model, 0, len(ms))
	for _, m := range ms {
		if hiddenModel(m.ID) {
			continue
		}
		out = append(out, m)
	}
	if len(out) == len(ms) {
		return ms
	}
	return out
}
