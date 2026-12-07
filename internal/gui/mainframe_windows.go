//go:build windows && !nogui

package gui

import (
	"sync/atomic"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/w32"
	"golang.org/x/sys/windows"
)

// The frameless main window (mainFrameless) keeps Windows' own resize
// border on its left, right and bottom. Puremilk_chun on X: after 0.1.4274
// the window couldn't be resized. Wails' frameless window answers
// WM_NCCALCSIZE with the whole window as its client area, so nothing is
// left of the frame, and only Wails' page script resizes it: a band
// SM_CXSIZEFRAME pixels wide (4 at 100%) inside the page's edge, which on
// the right is under the page's scrollbar and does nothing. Windows
// 11 is resized from the invisible band outside a window's visible edge,
// where 0.1.4273's framed window answered HTRIGHT and the like; on 4281
// it answered nothing and a drag there did nothing (tried on the Windows
// box). mainFrameCalc lets Windows work out the frame as for any framed
// window, then puts the client area's top back at the window's top, so
// the header is still the title bar and the page runs to the top edge;
// the top is resized by Wails' band inside the page. Maximised, the window
// has no frame to keep and Wails fits it to the work area; full screen it
// has no WS_THICKFRAME.

// mainHwnd is the main window's handle once it is made; 0 before.
var mainHwnd atomic.Uintptr

// mainWindowMsg is the main window's close and its header drag
// (appWndProc). Close hides the window; the process and the tray stay.
// A point in the header, aside from the buttons on its right, is the
// caption, so Windows drags the window. The height and the button strip
// are the page's, in CSS pixels, scaled by the window's DPI.
func mainWindowMsg(hwnd uintptr, msg uint32, _, lParam uintptr) (uintptr, bool) {
	if hwnd == 0 || hwnd != mainHwnd.Load() {
		return 0, false
	}
	switch msg {
	case w32.WM_CLOSE:
		w32.ShowWindow(hwnd, w32.SW_HIDE)
		return 0, true
	case w32.WM_NCLBUTTONDBLCLK:
		// A double-click on the caption would maximise. This window stays
		// the size the user left it.
		return 0, true
	case w32.WM_NCHITTEST:
		x := int(int16(lParam & 0xffff))
		y := int(int16((lParam >> 16) & 0xffff))
		cx, cy, ok := w32.ScreenToClient(hwnd, x, y)
		if !ok {
			return 0, false
		}
		cr := w32.GetClientRect(hwnd)
		if cr == nil {
			return 0, false
		}
		dpi := int(w32.GetDpiForWindow(hwnd))
		switch captionZone(cx, cy, int(cr.Right-cr.Left), dpi) {
		case captionDrag:
			return w32.HTCAPTION, true
		case captionButton:
			return w32.HTCLIENT, true
		default:
			return 0, false
		}
	}
	return 0, false
}

// mainFrameCalc answers WM_NCCALCSIZE for the main window (appWndProc).
func mainFrameCalc(hwnd uintptr, msg uint32, wParam, lParam uintptr) (uintptr, bool) {
	if msg != w32.WM_NCCALCSIZE || wParam == 0 || hwnd == 0 || hwnd != mainHwnd.Load() {
		return 0, false
	}
	if uint32(w32.GetWindowLong(hwnd, w32.GWL_STYLE))&w32.WS_THICKFRAME == 0 || w32.IsZoomed(hwnd) {
		return 0, false
	}
	r := *(**w32.RECT)(unsafe.Pointer(&lParam)) // rgrc[0], the window rect, first in NCCALCSIZE_PARAMS
	top := r.Top
	w32.DefWindowProc(hwnd, msg, wParam, lParam)
	r.Top = top
	return 0, true
}

// keepResizeFrame has the main window w keep its resize border: it is told
// apart from magpie's other windows by its handle, and its frame worked
// out again once the handle is known. That waits for the page to be
// ready: the first main window is made before Wails' main loop runs.
func keepResizeFrame(w *application.WebviewWindow) {
	w.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
		application.InvokeAsync(func() {
			p := uintptr(w.NativeWindow())
			if p == 0 || mainHwnd.Swap(p) == p {
				return
			}
			w32.SetWindowPos(p, 0, 0, 0, 0, 0, w32.SWP_NOMOVE|w32.SWP_NOSIZE|w32.SWP_NOZORDER|w32.SWP_NOACTIVATE|w32.SWP_FRAMECHANGED)
			// The bottom resize border is outside the webview. DWM draws it
			// black unless told the page's colour, a dark strip under the
			// off-white window.
			paintFrame(p, 0x00f3f5f6) // #f6f5f3
		})
	})
}

// paintFrame sets the Windows 11 border to c (COLORREF). Older Windows
// ignore the attribute.
func paintFrame(hwnd uintptr, c uint32) {
	proc := windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
	// DWMWA_BORDER_COLOR is 34.
	proc.Call(hwnd, 34, uintptr(unsafe.Pointer(&c)), 4)
}
