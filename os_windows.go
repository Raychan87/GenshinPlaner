//go:build windows

package main

import (
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

var (
	user32         = syscall.NewLazyDLL("user32.dll")
	kernel32       = syscall.NewLazyDLL("kernel32.dll")
	procMessageBox = user32.NewProc("MessageBoxW")
	procGetConsole = kernel32.NewProc("GetConsoleWindow")
)

// hasConsole ist false, wenn die .exe ohne Konsolenfenster gebaut wurde (-H windowsgui).
func hasConsole() bool {
	r, _, _ := procGetConsole.Call()
	return r != 0
}

// showError zeigt eine Windows-Meldungsbox.
func showError(msg string) {
	t, _ := syscall.UTF16PtrFromString("Genshin-Planer")
	m, _ := syscall.UTF16PtrFromString(msg)
	procMessageBox.Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), 0x10)
}

// findAppBrowser sucht Edge (ist auf jedem Windows 10/11) oder Chrome.
func findAppBrowser() string {
	var roots []string
	for _, v := range []string{"ProgramFiles(x86)", "ProgramFiles", "LocalAppData"} {
		if r := os.Getenv(v); r != "" {
			roots = append(roots, r)
		}
	}
	for _, rel := range []string{`Microsoft\Edge\Application\msedge.exe`, `Google\Chrome\Application\chrome.exe`} {
		for _, r := range roots {
			p := filepath.Join(r, rel)
			if st, e := os.Stat(p); e == nil && !st.IsDir() {
				return p
			}
		}
	}
	return ""
}
