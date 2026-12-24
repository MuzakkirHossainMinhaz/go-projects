package app

import (
	"errors"
	"fmt"
	"path/filepath"
	"time"

	notestore "NoteCLI/internal/notes"
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/glamour/v2"
	glamourstyles "charm.land/glamour/v2/styles"
)

func (m *Model) handleKey(msg tea.KeyPressMsg) (bool, tea.Cmd) {
	keyName := msg.String()
	m.statusMessage = ""

	if keyName == "ctrl+c" || keyName == "ctrl+q" {
		return true, tea.Quit
	}

	if m.showHelp {
		if keyName == "?" || keyName == "esc" {
			m.closeHelp()
		}
		return true, nil
	}

	if m.confirmDelete {
		switch keyName {
		case "y", "enter":
			return true, m.deleteSelectedNote()
		case "n", "esc":
			m.confirmDelete = false
			m.deleteTarget = item{}
			m.statusMessage = "Deletion cancelled"
		}
		return true, nil
	}

	switch m.screen {
	case screenHome:
		switch keyName {
		case "q":
			return true, tea.Quit
		case "ctrl+n":
			return true, m.showNewFile()
		case "ctrl+l":
			return true, m.showNotes()
		case "?":
			m.openHelp()
			return true, nil
		}

	case screenNewFile:
		switch keyName {
		case "esc":
			m.hideNewFile()
			return true, nil
		case "enter":
			return true, m.createNote()
		}

	case screenEditor:
		if m.confirmDiscard {
			switch keyName {
			case "ctrl+d":
				m.confirmDiscard = false
				return true, m.closeEditor()
			case "ctrl+s":
				m.confirmDiscard = false
				return true, m.saveNote()
			case "esc":
				m.confirmDiscard = false
				return true, nil
			default:
				m.confirmDiscard = false
			}
		}

		switch keyName {
		case "ctrl+s":
			return true, m.saveNote()

		case "esc":
			if m.editorMode == previewMode {
				return true, m.exitPreview()
			}
			if m.noteDirty {
				m.confirmDiscard = true
				m.statusMessage = "Unsaved changes · Ctrl+S save · Ctrl+D discard · Esc keep editing"
				return true, nil
			}
			return true, m.closeEditor()

		case "tab":
			if m.editorMode == previewMode {
				return true, m.exitPreview()
			}
			return true, m.enterPreview()
		}

	case screenList:
		if m.noteList.SettingFilter() {
			return false, nil
		}

		switch keyName {
		case "esc":
			if m.noteList.FilterState() != list.Unfiltered {
				return false, nil
			}
			m.hideNotes()
			return true, nil

		case "enter":
			selected, ok := m.noteList.SelectedItem().(item)
			if !ok || selected.path == "" {
				m.statusMessage = "No note selected"
				return true, nil
			}

			return true, m.openNote(selected.path)

		case "d", "delete":
			selected, ok := m.noteList.SelectedItem().(item)
			if !ok || selected.path == "" {
				m.statusMessage = "Select a note to delete"
				return true, nil
			}
			m.deleteTarget = selected
			m.confirmDelete = true
			return true, nil

		case "q":
			return true, tea.Quit

		case "ctrl+l":
			return true, m.refreshNotes()

		case "?":
			m.openHelp()
			return true, nil
		}
	}

	return false, nil
}

func (m *Model) handleNotesLoaded(msg notesLoadedMsg) (tea.Model, tea.Cmd) {
	if msg.err != nil {
		m.statusMessage = "Could not load notes"
		return m, nil
	}

	m.noteCount = len(msg.items)
	m.statusMessage = ""
	cmd := m.noteList.SetItems(msg.items)
	if m.screen == screenList {
		m.noteList.GoToStart()
	}
	return m, cmd
}

func (m *Model) showNewFile() tea.Cmd {
	m.closeHelp()
	m.screen = screenNewFile
	m.statusMessage = ""
	m.newFileInput.Reset()
	m.newFileInput.Blur()
	return m.newFileInput.Focus()
}

func (m *Model) hideNewFile() {
	m.screen = screenHome
	m.newFileInput.Blur()
}

func (m *Model) showNotes() tea.Cmd {
	m.closeHelp()
	m.noteList.ResetFilter()
	m.noteList.FilterInput.Blur()
	m.screen = screenList
	m.statusMessage = "Loading notes…"
	return loadNotes()
}

func (m *Model) refreshNotes() tea.Cmd {
	m.statusMessage = "Refreshing notes…"
	return loadNotes()
}

func (m *Model) hideNotes() {
	m.screen = screenHome
	m.noteList.ResetFilter()
	m.noteList.FilterInput.Blur()
}

func (m *Model) deleteSelectedNote() tea.Cmd {
	if m.deleteTarget.path == "" {
		m.confirmDelete = false
		m.statusMessage = "No note selected for deletion"
		return nil
	}

	target := m.deleteTarget
	if err := notestore.Delete(target.path); err != nil {
		m.confirmDelete = false
		m.deleteTarget = item{}
		m.statusMessage = fmt.Sprintf("Delete failed: %v", err)
		return nil
	}

	m.noteList.RemoveItem(m.noteList.GlobalIndex())
	m.noteCount = max(0, m.noteCount-1)
	m.confirmDelete = false
	m.deleteTarget = item{}
	m.statusMessage = "Deleted " + target.title
	return nil
}

func (m *Model) createNote() tea.Cmd {
	note, err := notestore.Create(m.newFileInput.Value())
	if err != nil {
		switch {
		case errors.Is(err, notestore.ErrExists):
			m.statusMessage = "A note with that name already exists"
		case errors.Is(err, notestore.ErrInvalidName):
			m.statusMessage = "Enter a valid note name"
		default:
			m.statusMessage = "Could not create note"
		}
		return nil
	}

	m.noteCount++
	insertCmd := m.noteList.InsertItem(0, item{
		title: note.Name,
		desc:  fmt.Sprintf("Modified: %s", note.Modified.Format("2006-01-02 15:04")),
		path:  note.Path,
	})
	return tea.Batch(insertCmd, m.openNote(note.Path))
}

func (m *Model) openNote(path string) tea.Cmd {
	content, err := notestore.Read(path)
	if err != nil {
		m.statusMessage = "Could not open note"
		return nil
	}

	m.noteTextArea.SetValue(content)
	m.notePath = path
	m.noteName = filepath.Base(path)
	m.screen = screenEditor
	m.editorMode = editMode
	m.noteDirty = false
	m.confirmDiscard = false
	m.lastSaved = time.Time{}
	m.statusMessage = ""
	m.preview.SetContent("")

	m.newFileInput.Blur()
	m.noteList.FilterInput.Blur()
	return m.noteTextArea.Focus()
}

func (m *Model) closeEditor() tea.Cmd {
	m.screen = screenList
	m.editorMode = editMode
	m.notePath = ""
	m.noteName = ""
	m.noteDirty = false
	m.confirmDiscard = false
	m.lastSaved = time.Time{}
	m.preview.SetContent("")
	m.noteTextArea.Blur()
	return nil
}

func (m *Model) enterPreview() tea.Cmd {
	m.editorMode = previewMode
	m.noteTextArea.Blur()
	m.refreshPreview()
	return nil
}

func (m *Model) exitPreview() tea.Cmd {
	m.editorMode = editMode
	return m.noteTextArea.Focus()
}

func (m *Model) refreshPreview() {
	if m.notePath == "" {
		m.preview.SetContent("")
		return
	}

	styleConfig := glamourstyles.DarkStyleConfig
	if !m.darkBackground {
		styleConfig = glamourstyles.LightStyleConfig
	}

	renderWidth := max(20, m.preview.Width()-m.preview.Style.GetHorizontalFrameSize()-3)
	renderer, err := glamour.NewTermRenderer(
		glamour.WithStyles(styleConfig),
		glamour.WithWordWrap(renderWidth),
		glamour.WithEmoji(),
		glamour.WithPreservedNewLines(),
		glamour.WithInlineTableLinks(true),
	)
	if err != nil {
		m.preview.SetContent("Preview unavailable")
		return
	}

	rendered, err := renderer.Render(m.noteTextArea.Value())
	if err != nil {
		rendered = m.noteTextArea.Value()
	}
	m.preview.SetContent(rendered)
	m.preview.GotoTop()
}

func (m *Model) saveNote() tea.Cmd {
	if m.notePath == "" {
		return nil
	}

	if err := notestore.Write(m.notePath, m.noteTextArea.Value()); err != nil {
		m.statusMessage = "Could not save note"
		return nil
	}

	m.noteDirty = false
	m.confirmDiscard = false
	m.lastSaved = time.Now()
	m.statusMessage = "Saved " + m.noteName
	return nil
}

func loadNotes() tea.Cmd {
	return func() tea.Msg {
		found, err := notestore.List()
		if err != nil {
			return notesLoadedMsg{err: err}
		}

		items := make([]list.Item, 0, len(found))
		for _, note := range found {
			items = append(items, item{
				title: note.Name,
				desc:  fmt.Sprintf("Modified: %s", note.Modified.Format("2006-01-02 15:04")),
				path:  note.Path,
			})
		}
		return notesLoadedMsg{items: items}
	}
}
