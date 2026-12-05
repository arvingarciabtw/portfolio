package main

import (
	"io"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/spinner"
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

type openingState struct {
	spinner spinner.Model
	index   int
}

type itemDelegate struct {
	list.DefaultDelegate
	state *openingState
}

type decoratedItem struct {
	list.DefaultItem
	suffix string
}

func (i decoratedItem) Title() string {
	return i.DefaultItem.Title() + " " + i.suffix
}

func (d itemDelegate) Render(w io.Writer, m list.Model, index int, it list.Item) {
	i, ok := it.(list.DefaultItem)
	if !ok {
		return
	}

	if d.state.index >= 0 && index == d.state.index {
		d.DefaultDelegate.Render(w, m, index, decoratedItem{
			DefaultItem: i,
			suffix:      d.state.spinner.View(),
		})
		return
	}

	d.DefaultDelegate.Render(w, m, index, it)
}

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
			key.WithHelp("enter", "open"),
		),
	}
}

func newItemDelegate(keys *delegateKeyMap, styles *styles, state *openingState) itemDelegate {
	d := list.NewDefaultDelegate()

	d.SetHeight(4)

	d.Styles.SelectedTitle = d.Styles.SelectedTitle.
		Foreground(lipgloss.Magenta).
		BorderLeftForeground(lipgloss.Magenta)

	d.Styles.SelectedDesc = d.Styles.SelectedDesc.
		Foreground(lipgloss.BrightBlack).
		BorderLeftForeground(lipgloss.Magenta)

	d.UpdateFunc = func(msg tea.Msg, m *list.Model) tea.Cmd {
		i, ok := m.SelectedItem().(item)
		if !ok {
			return nil
		}

		switch msg := msg.(type) {
		case tea.KeyPressMsg:
			switch {
			case key.Matches(msg, keys.choose):
				state.index = m.Index()
				return tea.Batch(
					openURL("https://"+i.url),
					state.spinner.Tick,
				)
			}
		}

		return nil
	}

	d.ShortHelpFunc = func() []key.Binding {
		return []key.Binding{keys.choose}
	}

	return itemDelegate{DefaultDelegate: d, state: state}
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
