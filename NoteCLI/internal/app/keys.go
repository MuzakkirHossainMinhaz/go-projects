package app

import "charm.land/bubbles/v2/key"

var (
	newNoteBinding = key.NewBinding(
		key.WithKeys("ctrl+n"),
		key.WithHelp("ctrl+n", "new note"),
	)
	listNotesBinding = key.NewBinding(
		key.WithKeys("ctrl+l"),
		key.WithHelp("ctrl+l", "notes"),
	)
	saveBinding = key.NewBinding(
		key.WithKeys("ctrl+s"),
		key.WithHelp("ctrl+s", "save"),
	)
	previewBinding = key.NewBinding(
		key.WithKeys("tab"),
		key.WithHelp("tab", "preview/edit"),
	)
	filterBinding = key.NewBinding(
		key.WithKeys("/"),
		key.WithHelp("/", "filter notes"),
	)
	openBinding = key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "open note"),
	)
	deleteBinding = key.NewBinding(
		key.WithKeys("d"),
		key.WithHelp("d", "delete note"),
	)
	backBinding = key.NewBinding(
		key.WithKeys("esc"),
		key.WithHelp("esc", "back"),
	)
	helpBinding = key.NewBinding(
		key.WithKeys("?"),
		key.WithHelp("?", "help"),
	)
	quitBinding = key.NewBinding(
		key.WithKeys("q", "ctrl+q", "ctrl+c"),
		key.WithHelp("q / ctrl+q", "quit"),
	)
)

type appKeyMap struct{}

func (appKeyMap) ShortHelp() []key.Binding {
	return []key.Binding{newNoteBinding, listNotesBinding, saveBinding, previewBinding, helpBinding, quitBinding}
}

func (appKeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{newNoteBinding, listNotesBinding, saveBinding, previewBinding},
		{filterBinding, openBinding, deleteBinding, backBinding, helpBinding, quitBinding},
	}
}

var noteKeys appKeyMap
