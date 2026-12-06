package main

import (
	"image/color"
	"sync"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	"charm.land/lipgloss/v2"
)

type listTab struct {
	name   string
	accent color.Color
	list   list.Model
}

type listSpec struct {
	name   string
	accent color.Color
	items  []list.Item
}

type model struct {
	styles        styles
	darkBG        bool
	width, height int
	once          *sync.Once
	lists         []listTab
	active        int
	copied        *copiedState
	keys          *listKeyMap
	delegateKeys  *delegateKeyMap
}

func initialModel() model {
	// Initialize the model and lists.
	m := model{}
	m.styles = newStyles(false) // default to dark background styles

	delegateKeys := newDelegateKeyMap()
	listKeys := newListKeyMap()
	copied := &copiedState{}

	specs := []listSpec{
		{
			name:   "projects",
			accent: lipgloss.Magenta,
			items: []list.Item{
				item{"ditto", "a system-wide keycaster in the terminal", "github.com/arvingarciabtw/ditto"},
				item{"portfolio", "web and terminal folio à la tui", "github.com/arvingarciabtw/portfolio"},
				item{"gitlarp", "pet project for larping your git commits", "github.com/arvingarciabtw/gitlarp"},
			},
		},
		{
			name:   "oss",
			accent: lipgloss.Blue,
			items: []list.Item{
				item{"the odin project", "free open source full stack curriculum", "www.theodinproject.com"},
				item{"bettergov", "philippine volunteer-led civic tech initiative", "bettergov.ph"},
				item{"bettercalapan", "open-source lgu initiative for my city", "bettercalapan.org"},
			},
		},
		{
			name:   "about",
			accent: lipgloss.Cyan,
			items: []list.Item{
				item{"philosophy", "care about your craft, the unix philosophy, be grug-brained", ""},
				item{"software", "linux, nixos, niri, noctalia, ghostty, neovim", ""},
				item{"games", "hollow knight, hades, pokemon, gta: san andreas, assassin's creed", ""},
				item{"music", "twenty one pilots, quadeca, tsubi club, cavetown, internet girl", ""},
				item{"conditions", "astigmatism, bronchial asthma", ""},
				item{"animals", "cats, dogs, fishes", ""},
			},
		},
	}

	// Setup lists.
	for _, spec := range specs {
		delegate := newItemDelegate(delegateKeys, copied, spec.accent)
		l := list.New(spec.items, delegate, 0, 0)
		l.AdditionalShortHelpKeys = func() []key.Binding {
			return []key.Binding{listKeys.nextList, listKeys.prevList}
		}
		l.AdditionalFullHelpKeys = func() []key.Binding {
			return []key.Binding{listKeys.toggleHelpMenu, listKeys.nextList, listKeys.prevList}
		}

		m.lists = append(m.lists, listTab{name: spec.name, accent: spec.accent, list: l})
	}

	m.copied = copied
	m.keys = listKeys
	m.delegateKeys = delegateKeys
	m.syncTabs()

	return m
}
