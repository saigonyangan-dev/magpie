package gui

import "testing"

func TestCaptionZoneDoesNotCoverThePage(t *testing.T) {
	// 96, 120 and 144 are 100%, 125% and 150%. The header buttons and the
	// rows below them stay client clicks at each of those.
	for _, dpi := range []int{0, 96, 120, 144, 192} {
		px := func(css int) int { return css * dpi / 96 }
		if dpi <= 0 {
			px = func(css int) int { return css }
		}
		width := px(660)
		points := []struct{ x, y int }{
			{px(40), px(24)},          // title
			{width - px(20), px(24)},  // close
			{width - px(180), px(24)}, // refresh / settings
			{px(40), px(80)},          // first row
			{px(40), px(400)},         // a bottom row
			{width - px(30), px(520)}, // a button on a bottom row
		}
		for _, p := range points {
			if got := captionZone(p.x, p.y, width, dpi); got != 0 {
				t.Errorf("dpi %d (%d,%d) hit %d, want a client click", dpi, p.x, p.y, got)
			}
		}
	}
}
