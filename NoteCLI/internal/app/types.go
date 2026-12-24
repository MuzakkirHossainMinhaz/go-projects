package app

import "charm.land/bubbles/v2/list"

type screen int

const (
	screenHome screen = iota
	screenNewFile
	screenEditor
	screenList
)

type editorMode int

const (
	editMode editorMode = iota
	previewMode
)

type notesLoadedMsg struct {
	items []list.Item
	err   error
}

type item struct {
	title string
	desc  string
	path  string
}

func (i item) Title() string       { return i.title }
func (i item) Description() string { return i.desc }
func (i item) FilterValue() string { return i.title }
