package main

import (
	"os/exec"
	"runtime"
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
		if err := cmd.Start(); err != nil {
			return openedMsg{err: err}
		}

		done := make(chan error, 1)
		go func() { done <- cmd.Wait() }()

		var err error
		select {
		case err = <-done:
		case <-time.After(3 * time.Second):
		}

		if elapsed := time.Since(start); elapsed < 600*time.Millisecond {
			time.Sleep(600*time.Millisecond - elapsed)
		}

		return openedMsg{err: err}
	}
}
