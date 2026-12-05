package main

import (
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type listKeyMap struct {
	toggleHelpMenu key.Binding
}

type delegateKeyMap struct {
	choose key.Binding
}

type item struct {
	title       string
	description string
	url         string
}

func (i item) Title() string       { return i.title }
func (i item) Description() string { return i.description + "\n" + i.url }
func (i item) FilterValue() string { return i.title }

func newListKeyMap() *listKeyMap {
	return &listKeyMap{
		toggleHelpMenu: key.NewBinding(
			key.WithKeys("H"),
			key.WithHelp("H", "toggle help"),
		),
	}
}

func newDelegateKeyMap() *delegateKeyMap {
	return &delegateKeyMap{
		choose: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "choose"),
		),
	}
}

func newItemDelegate(keys *delegateKeyMap, styles *styles) list.DefaultDelegate {
	d := list.NewDefaultDelegate()

	d.SetHeight(4)

	d.Styles.SelectedTitle = d.Styles.SelectedTitle.
		Foreground(lipgloss.Magenta).
		BorderLeftForeground(lipgloss.Magenta)

	d.Styles.SelectedDesc = d.Styles.SelectedDesc.
		Foreground(lipgloss.BrightBlack).
		BorderLeftForeground(lipgloss.Magenta)

	d.UpdateFunc = func(msg tea.Msg, m *list.Model) tea.Cmd {
		var title string

		if i, ok := m.SelectedItem().(item); ok {
			title = i.Title()
		} else {
			return nil
		}

		switch msg := msg.(type) {
		case tea.KeyPressMsg:
			switch {
			case key.Matches(msg, keys.choose):
				return m.NewStatusMessage(styles.statusMessage.Render("You chose " + title))
			}
		}

		return nil
	}

	d.ShortHelpFunc = func() []key.Binding {
		return []key.Binding{keys.choose}
	}

	return d
}

func (m *model) updateListProperties() {
	m.updateListSize()
	m.updateListStyles()
	m.updateModelStyles()
}

func (m *model) updateListSize() {
	h, v := m.styles.app.GetFrameSize()
	m.list.SetSize(m.width-h, m.height-v-m.headerHeight())
}

func (m *model) updateListStyles() {
	m.list.Styles.Title = m.styles.title
}

func (m *model) updateModelStyles() {
	m.styles = newStyles(m.darkBG)
}
