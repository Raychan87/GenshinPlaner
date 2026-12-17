//go:build !windows

package main

import (
	"fmt"
	"os/exec"
)

func hasConsole() bool { return true }

func showError(msg string) { fmt.Println("FEHLER: " + msg) }

// findAppBrowser sucht Chrome/Chromium/Edge für das App-Fenster.
func findAppBrowser() string {
	for _, n := range []string{"microsoft-edge", "google-chrome", "chromium", "chromium-browser"} {
		if p, e := exec.LookPath(n); e == nil {
			return p
		}
	}
	return ""
}
