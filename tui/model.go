package main

import (
	"sync"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
)

type model struct {
	styles        styles
	darkBG        bool
	width, height int
	once          *sync.Once
	list          list.Model
	keys          *listKeyMap
	delegateKeys  *delegateKeyMap
}

func initialModel() model {
	// Initialize the model and list.
	m := model{}
	m.styles = newStyles(false) // default to dark background styles

	delegateKeys := newDelegateKeyMap()
	listKeys := newListKeyMap()

	projects := []list.Item{
		item{"ditto", "a system-wide keyboard visualizer and keycaster", "github.com/arvingarciabtw/ditto"},
		item{"portfolio", "the one you're viewing right now", "github.com/arvingarciabtw/portfolio"},
		item{"gitlarp", "semi-automated way to larp your git commits", "github.com/arvingarciabtw/gitlarp"},
	}

	// Setup list.
	delegate := newItemDelegate(delegateKeys, &m.styles)
	projectList := list.New(projects, delegate, 0, 0)
	projectList.Title = "projects"
	projectList.Styles.Title = m.styles.title
	projectList.AdditionalFullHelpKeys = func() []key.Binding {
		return []key.Binding{
			listKeys.toggleHelpMenu,
		}
	}

	m.list = projectList
	m.keys = listKeys
	m.delegateKeys = delegateKeys

	return m
}
