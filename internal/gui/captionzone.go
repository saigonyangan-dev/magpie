package gui

// captionDrag and captionButton are the old header hit results. The page
// is not a native caption: a fixed band at the top covered Refresh and
// Settings once DPI and the real header disagreed. 0 is a client click.
const (
	captionDrag   = 2
	captionButton = 1
)

// captionZone is the header hit for a client point. The page, including
// the header and its buttons, is always a client click at every DPI.
// Windows still resizes from the frame outside that area. The header
// drags from the page (wails:drag), which ignores buttons, links and inputs.
func captionZone(x, y, width, dpi int) int {
	return 0
}
