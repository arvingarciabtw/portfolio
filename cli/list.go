package main

import (
	"image/color"
	"io"
	"time"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type listKeyMap struct {
	toggleHelpMenu key.Binding
	nextList       key.Binding
	prevList       key.Binding
}

type delegateKeyMap struct {
	choose key.Binding
}

type item struct {
	title       string
	description string
	url         string
}

var urlStyle = lipgloss.NewStyle().Foreground(lipgloss.Yellow)

func (i item) Title() string { return i.title }

func (i item) Description() string {
	if i.url == "" {
		return i.description
	}
	link := urlStyle.Hyperlink("https://" + i.url)
	return i.description + "\n" + link.Render(i.url)
}

func (i item) FilterValue() string { return i.title }

type copiedState struct {
	url string // which item wears the checkmark
	seq int    // which timer may remove it
}

type clearCopiedMsg struct{ seq int }

type itemDelegate struct {
	list.DefaultDelegate
	state *copiedState
}

type decoratedItem struct {
	list.DefaultItem
	suffix string
}

func (i decoratedItem) Title() string {
	return i.DefaultItem.Title() + " " + i.suffix
}

func (d itemDelegate) Render(w io.Writer, m list.Model, index int, it list.Item) {
	if i, ok := it.(item); ok && i.url != "" && i.url == d.state.url {
		it = decoratedItem{DefaultItem: i, suffix: "✓"}
	}
	d.DefaultDelegate.Render(w, m, index, it)
}

func newListKeyMap() *listKeyMap {
	return &listKeyMap{
		toggleHelpMenu: key.NewBinding(
			key.WithKeys("h"),
			key.WithHelp("h", "toggle help"),
		),
		nextList: key.NewBinding(
			key.WithKeys("tab"),
			key.WithHelp("tab", "next"),
		),
		prevList: key.NewBinding(
			key.WithKeys("shift+tab"),
			key.WithHelp("⇧tab", "prev"),
		),
	}
}

func newDelegateKeyMap() *delegateKeyMap {
	return &delegateKeyMap{
		choose: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "copy link"),
		),
	}
}

func newItemDelegate(keys *delegateKeyMap, state *copiedState, accent color.Color) itemDelegate {
	d := list.NewDefaultDelegate()

	d.SetHeight(3)

	d.Styles.SelectedTitle = d.Styles.SelectedTitle.
		Foreground(accent).
		BorderLeftForeground(accent)

	d.Styles.SelectedDesc = d.Styles.SelectedDesc.
		Foreground(lipgloss.BrightBlack).
		BorderLeftForeground(accent)

	d.UpdateFunc = func(msg tea.Msg, m *list.Model) tea.Cmd {
		i, ok := m.SelectedItem().(item)
		if !ok {
			return nil
		}

		switch msg := msg.(type) {
		case tea.KeyPressMsg:
			switch {
			case key.Matches(msg, keys.choose):
				if i.url == "" {
					return nil
				}

				state.url = i.url
				state.seq++
				seq := state.seq
				return tea.Batch(
					tea.SetClipboard("https://"+i.url),
					tea.Tick(2*time.Second, func(time.Time) tea.Msg {
						return clearCopiedMsg{seq: seq}
					}),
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
	m.updateModelStyles()
	m.syncTabs()
	m.updateListSize()
}

func (m *model) updateListSize() {
	h, v := m.styles.app.GetFrameSize()
	for i := range m.lists {
		m.lists[i].list.SetSize(m.width-h, m.height-v-m.headerHeight())
	}
}

func (m *model) updateModelStyles() {
	m.styles = newStyles(m.darkBG)
}
