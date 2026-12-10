//go:build windows && !nogui && relayonly

package gui

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
	"unsafe"

	_ "embed"

	"github.com/wailsapp/wails/v3/pkg/w32"
	"github.com/yetone/magpie/internal/settings"
	"golang.org/x/sys/windows"
)

//go:embed webview2bootstrap.exe
var webView2Bootstrap []byte

// webView2AutoInstall runs the bundled Evergreen bootstrapper when the
// runtime is missing or broken, under a native progress window. The window
// is Win32, not WebView2. It returns nil once the registry reports a runtime.
func webView2AutoInstall() error {
	dir, exe, err := writeWebView2Bootstrap()
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	lang := trayLang(settings.Shared().Lang, systemLang)
	title, text := webView2ProgressText(lang)
	hwnd := openWebView2Progress(title, text)
	defer closeWebView2Progress(hwnd)
	log.Printf("webview: installing Microsoft Edge WebView2")
	if err := runWebView2Bootstrap(exe, hwnd); err != nil && !webView2FromRegistry() {
		return err
	}
	if !webView2FromRegistry() {
		return fmt.Errorf("WebView2 did not register")
	}
	log.Printf("webview: Microsoft Edge WebView2 is installed")
	return nil
}

func writeWebView2Bootstrap() (dir, exe string, err error) {
	if len(webView2Bootstrap) < 100000 || string(webView2Bootstrap[:2]) != "MZ" {
		return "", "", fmt.Errorf("bundled WebView2 bootstrapper is missing")
	}
	dir, err = os.MkdirTemp("", "relay-webview2-")
	if err != nil {
		return "", "", err
	}
	exe = filepath.Join(dir, "MicrosoftEdgeWebview2Setup.exe")
	if err = os.WriteFile(exe, webView2Bootstrap, 0o700); err != nil {
		os.RemoveAll(dir)
		return "", "", err
	}
	return dir, exe, nil
}

// webView2UpgradeOld runs the bundled bootstrapper when the registered
// runtime is older than webView2MinMajor. It does not show a window and
// does not ask for permission. The caller starts it in the background.
func webView2UpgradeOld(before string) {
	webView2UpgradeOnce.Do(func() {
		log.Printf("webview: runtime pv %s before upgrade", before)
		dir, exe, err := writeWebView2Bootstrap()
		if err != nil {
			log.Printf("webview: upgrade: %v", err)
			return
		}
		defer os.RemoveAll(dir)
		cmd := exec.Command(exe, "/silent", "/install")
		if err := cmd.Run(); err != nil {
			log.Printf("webview: upgrade bootstrapper: %v", err)
		}
		deadline := time.Now().Add(3 * time.Minute)
		after := webView2RegisteredPV()
		for webView2TooOld(after) && time.Now().Before(deadline) {
			time.Sleep(2 * time.Second)
			after = webView2RegisteredPV()
		}
		log.Printf("webview: runtime pv %s after upgrade", after)
	})
}

var webView2UpgradeOnce sync.Once

func webView2ProgressText(lang string) (title, text string) {
	title = productName()
	switch {
	case lang == "zh-TW":
		return title, "正在自動安裝 Microsoft Edge WebView2…"
	case len(lang) >= 2 && lang[:2] == "zh":
		return title, "正在自动安装 Microsoft Edge WebView2…"
	default:
		return title, "Installing Microsoft Edge WebView2…"
	}
}

func runWebView2Bootstrap(exe string, hwnd w32.HWND) error {
	err := waitBootstrap(exe, hwnd, false)
	if err == nil || webView2FromRegistry() {
		return err
	}
	log.Printf("webview: silent WebView2 install did not register (%v); asking Windows for permission", err)
	return waitBootstrap(exe, hwnd, true)
}

func waitBootstrap(exe string, hwnd w32.HWND, elevate bool) error {
	var cmd *exec.Cmd
	if !elevate {
		cmd = exec.Command(exe, "/silent", "/install")
		if err := cmd.Start(); err != nil {
			return err
		}
	} else {
		verb, _ := windows.UTF16PtrFromString("runas")
		file, _ := windows.UTF16PtrFromString(exe)
		args, _ := windows.UTF16PtrFromString("/silent /install")
		if err := windows.ShellExecute(windows.Handle(hwnd), verb, file, args, nil, windows.SW_SHOWNORMAL); err != nil {
			return err
		}
	}
	deadline := time.Now().Add(6 * time.Minute)
	var exited time.Time
	for time.Now().Before(deadline) {
		pumpWebView2Progress()
		if webView2FromRegistry() {
			return nil
		}
		// The bootstrapper often exits before EdgeUpdate writes pv. Wait
		// after that exit before asking Windows for permission.
		if cmd != nil && procDone(cmd) {
			if exited.IsZero() {
				exited = time.Now()
			}
			if !elevate && time.Since(exited) > 90*time.Second {
				return fmt.Errorf("bootstrapper exited")
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
	return fmt.Errorf("timed out installing WebView2")
}

func procDone(cmd *exec.Cmd) bool {
	if cmd.ProcessState != nil {
		return true
	}
	if cmd.Process == nil {
		return false
	}
	// Wait is called once from a helper so the loop can poll.
	select {
	case <-cmdWait(cmd):
		return true
	default:
		return false
	}
}

type cmdWaiter struct {
	ch   chan struct{}
	when time.Time
}

var waits = map[*exec.Cmd]*cmdWaiter{}

func cmdWait(cmd *exec.Cmd) <-chan struct{} {
	w, ok := waits[cmd]
	if !ok {
		w = &cmdWaiter{ch: make(chan struct{}), when: time.Now()}
		waits[cmd] = w
		go func() {
			_ = cmd.Wait()
			close(w.ch)
		}()
	}
	return w.ch
}

func cmdStart(cmd *exec.Cmd) time.Time {
	if w := waits[cmd]; w != nil {
		return w.when
	}
	return time.Now()
}

var progressProc = windows.NewCallback(func(hwnd, msg, wp, lp uintptr) uintptr {
	if msg == 0x0010 { // WM_CLOSE: the install has to finish
		return 0
	}
	return w32.DefWindowProc(hwnd, uint32(msg), wp, lp)
})

func openWebView2Progress(title, text string) w32.HWND {
	initProgressBar()
	class, _ := windows.UTF16PtrFromString("RelayWebView2Install")
	wc := w32.WNDCLASSEX{
		WndProc:    progressProc,
		Instance:   w32.GetModuleHandle(""),
		ClassName:  class,
		Background: w32.HBRUSH(w32.COLOR_WINDOW + 1),
	}
	wc.Size = uint32(unsafe.Sizeof(wc))
	w32.RegisterClassEx(&wc)
	name, _ := windows.UTF16PtrFromString(title)
	sw, sh := w32.GetSystemMetrics(0), w32.GetSystemMetrics(1)
	const ww, wh = 460, 130
	hwnd := w32.CreateWindowEx(0, class, name, 0x00C00000|0x00080000|0x10000000,
		(sw-ww)/2, (sh-wh)/2, ww, wh, 0, 0, wc.Instance, nil)
	if hwnd == 0 {
		return 0
	}
	label, _ := windows.UTF16PtrFromString(text)
	static, _ := windows.UTF16PtrFromString("STATIC")
	w32.CreateWindowEx(0, static, label, 0x40000000|0x10000000,
		16, 16, ww-32, 36, hwnd, 0, wc.Instance, nil)
	progClass, _ := windows.UTF16PtrFromString("msctls_progress32")
	bar := w32.CreateWindowEx(0, progClass, nil, 0x40000000|0x10000000|0x08,
		16, 64, ww-32, 22, hwnd, 0, wc.Instance, nil)
	if bar != 0 {
		w32.SendMessage(bar, 0x0400+10, 1, 30) // PBM_SETMARQUEE
	}
	w32.ShowWindow(hwnd, w32.SW_SHOWNORMAL)
	w32.UpdateWindow(hwnd)
	return hwnd
}

func closeWebView2Progress(hwnd w32.HWND) {
	if hwnd != 0 {
		w32.DestroyWindow(hwnd)
	}
}

func pumpWebView2Progress() {
	var msg w32.MSG
	for w32.PeekMessage(&msg, 0, 0, 0, 1) {
		w32.TranslateMessage(&msg)
		w32.DispatchMessage(&msg)
	}
}

func initProgressBar() {
	type icc struct{ size, flags uint32 }
	c := icc{size: 8, flags: 0x00000020}
	windows.NewLazySystemDLL("comctl32.dll").NewProc("InitCommonControlsEx").Call(uintptr(unsafe.Pointer(&c)))
}
