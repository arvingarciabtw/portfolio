package main

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

type openedMsg struct {
	err error
}

func openURL(url string) tea.Cmd {
	return func() tea.Msg {
		var cmd *exec.Cmd

		switch runtime.GOOS {
		case "darwin":
			cmd = exec.Command("open", url)
		case "windows":
			cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
		default:
			cmd = exec.Command("xdg-open", url)
		}

		start := time.Now()
		out, err := cmd.CombinedOutput()
		if err != nil {
			if msg := strings.TrimSpace(string(out)); msg != "" {
				err = fmt.Errorf("%w: %s", err, msg)
			}
		}

		// Keep the spinner visible for a moment even if the opener returns fast.
		if elapsed := time.Since(start); elapsed < 600*time.Millisecond {
			time.Sleep(600*time.Millisecond - elapsed)
		}

		return openedMsg{err: err}
	}
}
