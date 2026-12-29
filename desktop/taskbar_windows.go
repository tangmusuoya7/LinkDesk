package main

import (
	wv "github.com/jchv/go-webview2"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

// A separate UI process keeps the tray service alive if the WebView runtime is unavailable.
func nativeWindow() bool {
	if len(os.Args) != 2 || os.Args[1] != "--panel" {
		return false
	}
	raw, e := io.ReadAll(io.LimitReader(os.Stdin, 128))
	if e != nil || !regexp.MustCompile(`^http://127\.0\.0\.1:[0-9]{1,5}/#[a-zA-Z0-9_-]{32}$`).Match(raw) {
		os.Exit(2)
	}
	runtime.LockOSThread()
	ole := syscall.NewLazyDLL("ole32.dll")
	hr, _, _ := ole.NewProc("CoInitializeEx").Call(0, 2)
	if int32(hr) < 0 {
		os.Exit(3)
	}
	defer ole.NewProc("CoUninitialize").Call()
	name, _ := syscall.UTF16PtrFromString("LinkDesk.Desktop.Panel")
	syscall.NewLazyDLL("shell32.dll").NewProc("SetCurrentProcessExplicitAppUserModelID").Call(uintptr(unsafe.Pointer(name)))
	u.NewProc("SetProcessDPIAware").Call()
	w := wv.NewWithOptions(wv.WebViewOptions{AutoFocus: true, DataPath: filepath.Join(os.Getenv("LOCALAPPDATA"), "LinkDesk", "WebView"), WindowOptions: wv.WindowOptions{Title: "LinkDesk", Width: 1190, Height: 820, Center: true, IconId: 1}})
	if w == nil {
		os.Exit(4)
	}
	defer w.Destroy()
	w.Navigate(string(raw))
	w.Run()
	return true
}
func openWindow(link string) {
	go func() {
		exe, err := os.Executable()
		if err == nil {
			cmd := exec.Command(exe, "--panel")
			cmd.Stdin = strings.NewReader(link)
			if cmd.Run() == nil {
				return
			}
		}
		browserWindow(link)
	}()
}
