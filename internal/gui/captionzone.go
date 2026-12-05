package gui

// captionDrag and captionButton are what captionZone returns for a point
// in the header. 0 is outside the header.
const (
	captionDrag   = 2
	captionButton = 1
)

// captionZone is the header hit for a client point. dpi is the window's
// DPI (96 when unknown). The header is 72 CSS pixels. The right-hand
// strip is the header's own buttons plus minimise and close, and stays a
// client click.
func captionZone(x, y, width, dpi int) int {
	if dpi <= 0 {
		dpi = 96
	}
	px := func(css int) int { return css * dpi / 96 }
	if y < 0 || y >= px(72) || x < 0 || width <= 0 || x >= width {
		return 0
	}
	if x >= width-px(46*2+240) {
		return captionButton
	}
	return captionDrag
}
