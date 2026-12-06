package main

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

type styles struct {
	app           lipgloss.Style
	tabBar        lipgloss.Style
	tab           lipgloss.Style
	description   lipgloss.Style
	url           lipgloss.Style
	statusMessage lipgloss.Style
}

func newStyles(darkBG bool) styles {
	return styles{
		app: lipgloss.NewStyle().
			Padding(1, 2),
		tabBar: lipgloss.NewStyle().
			Padding(0, 0, 1, 1),
		tab: lipgloss.NewStyle().
			Foreground(lipgloss.BrightBlack).
			Padding(0, 1),
		description: lipgloss.NewStyle().
			Foreground(lipgloss.BrightBlack),
		url: lipgloss.NewStyle().
			Foreground(lipgloss.Yellow),
		statusMessage: lipgloss.NewStyle().
			Foreground(lipgloss.Green),
	}
}

func (s styles) activeTab(accent color.Color) lipgloss.Style {
	return s.tab.
		Foreground(lipgloss.Black).
		Background(accent)
}
