package main

import (
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"charm.land/ssh"
)

func teaHandler(s ssh.Session) (tea.Model, []tea.ProgramOption) {
	m := initialModel()
	return m, []tea.ProgramOption{}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(
		tea.RequestBackgroundColor,
	)
}

func (m model) headerView() string {
	return lipgloss.NewStyle().PaddingLeft(2).Render(lipgloss.JoinVertical(
		lipgloss.Left,
		"arvin garcia",
		"",
		m.styles.description.Render("swe based in the philippines, currently @ cortico."),
		m.styles.description.Render("enjoyer of terminals, tuis, and design."),
		"",
		"",
	))
}

func (m model) headerHeight() int {
	return lipgloss.Height(m.headerView())
}

func (m model) View() tea.View {
	v := tea.NewView(m.styles.app.Render(lipgloss.JoinVertical(
		lipgloss.Left,
		m.headerView(),
		m.list.View(),
	)))
	v.AltScreen = true
	return v
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.BackgroundColorMsg:
		m.darkBG = msg.IsDark()
		m.updateListProperties()
		return m, nil

	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.updateListProperties()
		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.opening.spinner, cmd = m.opening.spinner.Update(msg)
		if m.opening.index < 0 {
			return m, nil
		}
		return m, cmd

	case openedMsg:
		m.opening.index = -1
		if msg.err != nil {
			return m, m.list.NewStatusMessage(m.styles.statusMessage.Render("could not open: " + msg.err.Error()))
		}
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		// Don't match any of the keys below if we're actively filtering.
		if m.list.FilterState() == list.Filtering {
			break
		}

		switch {
		case key.Matches(msg, m.keys.toggleHelpMenu):
			m.list.SetShowHelp(!m.list.ShowHelp())
			return m, nil
		}
	}

	// This will also call our delegate's update function.
	newListModel, cmd := m.list.Update(msg)
	m.list = newListModel
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}
