package agent

import "testing"

// A Spotlight ask that fails (a timeout) keeps the answer before it and is
// tried again soon, not taken as no ZCode for spotlightFresh.
func TestZCodeSpotlightKeepsAnswerOnFailure(t *testing.T) {
	was := zcodeAsk
	t.Cleanup(func() {
		zcodeAsk = was
		zcodeFound.Lock()
		zcodeFound.paths, zcodeFound.asked, zcodeFound.fresh = nil, false, 0
		zcodeFound.Unlock()
	})
	zcodeAsk = func() ([]string, bool) { return []string{"/Applications/Tools/ZCode.app"}, true }
	zcodeRefresh()
	zcodeAsk = func() ([]string, bool) { return nil, false }
	zcodeRefresh()
	zcodeFound.Lock()
	defer zcodeFound.Unlock()
	if len(zcodeFound.paths) != 1 || zcodeFound.fresh != zcodeRetry || !zcodeFound.asked {
		t.Errorf("after a failed ask: %v fresh %v", zcodeFound.paths, zcodeFound.fresh)
	}
}
