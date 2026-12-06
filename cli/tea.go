package main

import (
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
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

func (m model) tabsString() string {
	tabs := make([]string, len(m.lists))
	for i, l := range m.lists {
		style := m.styles.tab
		if i == m.active {
			style = m.styles.activeTab(l.accent)
		}
		tabs[i] = style.Render(l.name)
	}
	return strings.Join(tabs, "   ")
}

func (m *model) syncTabs() {
	title := m.tabsString()
	for i := range m.lists {
		m.lists[i].list.Title = title
		m.lists[i].list.Styles.Title = lipgloss.NewStyle()
		m.lists[i].list.Styles.TitleBar = m.styles.tabBar
	}
}

func (m model) View() tea.View {
	v := tea.NewView(m.styles.app.Render(lipgloss.JoinVertical(
		lipgloss.Left,
		m.headerView(),
		m.lists[m.active].list.View(),
	)))
	v.AltScreen = true
	return v
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.BackgroundColorMsg:
		m.darkBG = msg.IsDark()
		m.updateListProperties()
		return m, nil

	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.updateListProperties()
		return m, nil

	case clearCopiedMsg:
		// Only the newest timer may remove the checkmark.
		if msg.seq == m.copied.seq {
			m.copied.url = ""
		}
		return m, nil

	case tea.KeyPressMsg:
		// Don't match any of the keys below if we're actively filtering.
		if m.lists[m.active].list.FilterState() == list.Filtering {
			break
		}

		switch {
		case key.Matches(msg, m.keys.toggleHelpMenu):
			m.lists[m.active].list.SetShowHelp(!m.lists[m.active].list.ShowHelp())
			return m, nil
		case key.Matches(msg, m.keys.nextList):
			m.active = (m.active + 1) % len(m.lists)
			m.syncTabs()
			return m, nil
		case key.Matches(msg, m.keys.prevList):
			m.active = (m.active - 1 + len(m.lists)) % len(m.lists)
			m.syncTabs()
			return m, nil
		}
	}

	// This will also call our delegate's update function.
	newListModel, cmd := m.lists[m.active].list.Update(msg)
	m.lists[m.active].list = newListModel

	return m, cmd
}
