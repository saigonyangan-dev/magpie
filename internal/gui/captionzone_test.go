package gui

import "testing"

func TestCaptionZoneScalesWithDPI(t *testing.T) {
	for _, dpi := range []int{96, 120, 144, 192} {
		px := func(css int) int { return css * dpi / 96 }
		if got := captionZone(40, px(24), 800, dpi); got != captionDrag {
			t.Errorf("dpi %d header: %d", dpi, got)
		}
		if got := captionZone(800-px(20), px(24), 800, dpi); got != captionButton {
			t.Errorf("dpi %d button: %d", dpi, got)
		}
		if got := captionZone(40, px(80), 800, dpi); got != 0 {
			t.Errorf("dpi %d below header: %d", dpi, got)
		}
	}
}
