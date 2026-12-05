package main

import "charm.land/lipgloss/v2"

type styles struct {
	app           lipgloss.Style
	title         lipgloss.Style
	description   lipgloss.Style
	statusMessage lipgloss.Style
}

func newStyles(darkBG bool) styles {
	return styles{
		app: lipgloss.NewStyle().
			Padding(1, 2),
		title: lipgloss.NewStyle().
			Foreground(lipgloss.Black).
			Background(lipgloss.Magenta).
			Padding(0, 1),
		description: lipgloss.NewStyle().
			Foreground(lipgloss.BrightBlack),
		statusMessage: lipgloss.NewStyle().
			Foreground(lipgloss.Green),
	}
}
