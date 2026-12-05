//go:build windows

package cli

import (
	"fmt"
	"syscall"
	"time"
	"unsafe"
)

// diagWindow prints the running Relay Launcher main window and, when action
// is set, changes it. It does not start a second app. Hit-testing sends
// WM_NCHITTEST the way the shell does: a point in the title-bar header
// should be HTCAPTION, and a point on the close button should be HTCLIENT
// (the button is a page control, not a system caption button).
func diagWindow(action string) error {
	hwnd, err := relayMainWindow()
	if err != nil {
		return err
	}
	fmt.Printf("hwnd=0x%X\n", hwnd)
	printStyles(hwnd)
	printHit(hwnd)
	if action == "" {
		return nil
	}
	switch action {
	case "minimize":
		showWindow(hwnd, swMinimize)
	case "restore":
		showWindow(hwnd, swRestore)
	case "hide":
		// The app's close path: WM_CLOSE is cancelled and the window hides.
		// The process and the tray icon keep running.
		sendMessage(hwnd, wmClose, 0, 0)
	case "show":
		showWindow(hwnd, swShow)
		if isIconic(hwnd) {
			showWindow(hwnd, swRestore)
		}
	case "drag":
		dragWindow(hwnd)
		return nil
	default:
		return fmt.Errorf("unknown --diag-window action %q", action)
	}
	fmt.Printf("after=%s visible=%t iconic=%t\n", action, isWindowVisible(hwnd), isIconic(hwnd))
	return nil
}

const (
	gwlStyle        = ^uintptr(15) // GWL_STYLE, -16
	wsCaption       = 0x00C00000
	wsSysmenu       = 0x00080000
	wsThickframe    = 0x00040000
	wsMinimizebox   = 0x00020000
	wsMaximizebox   = 0x00010000
	wsVisible       = 0x10000000
	wsMinimize      = 0x20000000
	wsMaximize      = 0x01000000
	wsPopup         = 0x80000000
	wsBorder        = 0x00800000
	wmNchittest     = 0x0084
	wmNcLButtonDown = 0x00A1
	wmClose         = 0x0010
	swHide          = 0
	swShow          = 5
	swMinimize      = 6
	swRestore       = 9
	htNowhere       = 0
	htClient        = 1
	htCaption       = 2
	htMinbutton     = 8
	htMaxbutton     = 9
	htClose         = 20
	htTransparent   = -1
)

var (
	user32              = syscall.NewLazyDLL("user32.dll")
	procEnumWindows     = user32.NewProc("EnumWindows")
	procGetWindowTextW  = user32.NewProc("GetWindowTextW")
	procShowWindow      = user32.NewProc("ShowWindow")
	procIsWindowVisible = user32.NewProc("IsWindowVisible")
	procIsIconic        = user32.NewProc("IsIconic")
	procGetWindowLong   = user32.NewProc("GetWindowLongPtrW")
	procGetWindowRect   = user32.NewProc("GetWindowRect")
	procSendMessageW    = user32.NewProc("SendMessageW")
	procGetPlacement    = user32.NewProc("GetWindowPlacement")
	procGetDpi          = user32.NewProc("GetDpiForWindow")
	procSetCursor       = user32.NewProc("SetCursorPos")
	procSendInput       = user32.NewProc("SendInput")
	procSetForeground   = user32.NewProc("SetForegroundWindow")
)

func dragWindow(hwnd uintptr) {
	var before winRect
	procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&before)))
	dpi := dpiFor(hwnd)
	px := func(css int32) int32 { return css * int32(dpi) / 96 }
	x, y := before.Left+px(40), before.Top+px(24)
	procSetForeground.Call(hwnd)
	procSetCursor.Call(uintptr(x), uintptr(y))
	// The page's drag starts after the click, so a burst of SendInput
	// finishes before it. Hold the button down, then block in the caption
	// drag while another thread moves and releases.
	sendMouse(0x0002, 0, 0)
	done := make(chan struct{})
	go func() {
		time.Sleep(80 * time.Millisecond)
		for i := 0; i < 8; i++ {
			sendMouse(0x0001, 20, 0)
			time.Sleep(20 * time.Millisecond)
		}
		sendMouse(0x0004, 0, 0)
		close(done)
	}()
	sendMessage(hwnd, wmNcLButtonDown, htCaption, 0)
	<-done
	var after winRect
	procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&after)))
	fmt.Printf("drag dpi=%d point=%d,%d from=%d,%d now=%d,%d moved=%t\n", dpi, x, y, before.Left, before.Top, after.Left, after.Top, after.Left != before.Left || after.Top != before.Top)
}

func sendMouse(flags uint32, dx, dy int32) {
	// INPUT is type (DWORD) then a union aligned to pointer size.
	var in struct {
		Type   uint32
		_      uint32
		Dx, Dy int32
		Data   uint32
		Flags  uint32
		Time   uint32
		Extra  uintptr
	}
	in.Flags, in.Dx, in.Dy = flags, dx, dy
	procSendInput.Call(1, uintptr(unsafe.Pointer(&in)), unsafe.Sizeof(in))
}

type winRect struct{ Left, Top, Right, Bottom int32 }
type winPoint struct{ X, Y int32 }
type winPlacement struct {
	Length           uint32
	Flags            uint32
	ShowCmd          uint32
	Min, Max         winPoint
	RcNormalPosition winRect
}

func relayMainWindow() (uintptr, error) {
	var found []uintptr
	cb := syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		buf := make([]uint16, 256)
		procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
		if syscall.UTF16ToString(buf) == "Relay Launcher" {
			found = append(found, hwnd)
		}
		return 1
	})
	procEnumWindows.Call(cb, 0)
	if len(found) == 0 {
		return 0, fmt.Errorf("no Relay Launcher window is open")
	}
	best, bestScore := found[0], -1
	for _, hwnd := range found {
		var wp winPlacement
		wp.Length = uint32(unsafe.Sizeof(wp))
		procGetPlacement.Call(hwnd, uintptr(unsafe.Pointer(&wp)))
		w := int(wp.RcNormalPosition.Right - wp.RcNormalPosition.Left)
		h := int(wp.RcNormalPosition.Bottom - wp.RcNormalPosition.Top)
		vis, icon := isWindowVisible(hwnd), isIconic(hwnd)
		fmt.Printf("candidate hwnd=0x%X normal=%dx%d visible=%t iconic=%t\n", hwnd, w, h, vis, icon)
		// Both windows are titled Relay Launcher. The tray panel is the
		// smaller one (about 605x755) and can be the only visible window
		// while the main window is hidden. Size picks the main window;
		// visibility only breaks a tie.
		if w < 0 {
			w = -w
		}
		if h < 0 {
			h = -h
		}
		score := w * h
		if vis && !icon {
			score++
		}
		if score > bestScore {
			best, bestScore = hwnd, score
		}
	}
	fmt.Printf("chosen hwnd=0x%X\n", best)
	return best, nil
}

func printStyles(hwnd uintptr) {
	style, _, _ := procGetWindowLong.Call(hwnd, gwlStyle)
	s := uint32(style)
	fmt.Printf("style=0x%08X", s)
	for _, bit := range []struct {
		mask uint32
		name string
	}{
		{wsCaption, "WS_CAPTION"},
		{wsSysmenu, "WS_SYSMENU"},
		{wsThickframe, "WS_THICKFRAME"},
		{wsMinimizebox, "WS_MINIMIZEBOX"},
		{wsMaximizebox, "WS_MAXIMIZEBOX"},
		{wsVisible, "WS_VISIBLE"},
		{wsMinimize, "WS_MINIMIZE"},
		{wsMaximize, "WS_MAXIMIZE"},
		{wsPopup, "WS_POPUP"},
		{wsBorder, "WS_BORDER"},
	} {
		if s&bit.mask != 0 {
			fmt.Printf(" %s", bit.name)
		}
	}
	fmt.Printf("\nvisible=%t iconic=%t\n", isWindowVisible(hwnd), isIconic(hwnd))
}

func printHit(hwnd uintptr) {
	var r winRect
	procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	dpi := dpiFor(hwnd)
	px := func(css int32) int32 { return css * int32(dpi) / 96 }
	// 24 CSS px down is inside the 72 CSS px header; 40 from the left is
	// the title, not the buttons. 20 CSS px in from the right is close.
	hx, hy := r.Left+px(40), r.Top+px(24)
	bx, by := r.Right-px(20), r.Top+px(24)
	fmt.Printf("dpi=%d header_point=%d,%d hit=%s\n", dpi, hx, hy, hitAt(hwnd, hx, hy))
	fmt.Printf("button_point=%d,%d hit=%s\n", bx, by, hitAt(hwnd, bx, by))
}

func dpiFor(hwnd uintptr) uint32 {
	r, _, _ := procGetDpi.Call(hwnd)
	if r == 0 {
		return 96
	}
	return uint32(r)
}

func hitAt(hwnd uintptr, x, y int32) string {
	lp := uintptr(uint32(uint16(x)) | uint32(uint16(y))<<16)
	code, _, _ := procSendMessageW.Call(hwnd, wmNchittest, 0, lp)
	return hitName(int32(code))
}

func hitName(code int32) string {
	switch code {
	case htClient:
		return "HTCLIENT"
	case htCaption:
		return "HTCAPTION"
	case htClose:
		return "HTCLOSE"
	case htMinbutton:
		return "HTMINBUTTON"
	case htMaxbutton:
		return "HTMAXBUTTON"
	case htNowhere:
		return "HTNOWHERE"
	case htTransparent:
		return "HTTRANSPARENT"
	default:
		return fmt.Sprintf("HT_%d", code)
	}
}

func showWindow(hwnd uintptr, cmd int) {
	procShowWindow.Call(hwnd, uintptr(cmd))
}

func sendMessage(hwnd uintptr, msg, wparam, lparam uintptr) {
	procSendMessageW.Call(hwnd, msg, wparam, lparam)
}

func isWindowVisible(hwnd uintptr) bool {
	r, _, _ := procIsWindowVisible.Call(hwnd)
	return r != 0
}

func isIconic(hwnd uintptr) bool {
	r, _, _ := procIsIconic.Call(hwnd)
	return r != 0
}
