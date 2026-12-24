package app

import (
	"testing"

	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/viewport"
)

func TestCloseEditorReturnsToNotesList(t *testing.T) {
	m := &Model{
		screen:       screenEditor,
		editorMode:   previewMode,
		notePath:     "note.md",
		noteName:     "note.md",
		noteDirty:    true,
		noteTextArea: textarea.New(),
		preview:      viewport.New(),
	}

	if cmd := m.closeEditor(); cmd != nil {
		t.Fatal("closeEditor() returned an unexpected command")
	}
	if m.screen != screenList {
		t.Fatalf("closeEditor() screen = %v, want %v", m.screen, screenList)
	}
	if m.notePath != "" || m.noteName != "" || m.noteDirty || m.editorMode != editMode {
		t.Fatal("closeEditor() did not clear editor state")
	}
}
