package app

import (
	"time"

	notestore "NoteCLI/internal/notes"
	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
)

type Model struct {
	width          int
	height         int
	contentWidth   int
	contentHeight  int
	screen         screen
	editorMode     editorMode
	statusMessage  string
	showHelp       bool
	darkBackground bool

	palette   palette
	noteCount int
	noteDirty bool
	lastSaved time.Time

	newFileInput textinput.Model
	noteTextArea textarea.Model
	noteList     list.Model
	preview      viewport.Model
	help         help.Model

	notePath       string
	noteName       string
	confirmDiscard bool
	confirmDelete  bool
	deleteTarget   item
}

func NewModel() (*Model, error) {
	if err := notestore.Ensure(); err != nil {
		return nil, err
	}

	newFileInput := textinput.New()
	newFileInput.Placeholder = "meeting-notes"
	newFileInput.Prompt = "› "
	newFileInput.CharLimit = 156

	noteTextArea := textarea.New()
	noteTextArea.Placeholder = "Write your note here..."
	noteTextArea.Prompt = ""
	noteTextArea.ShowLineNumbers = false
	noteTextArea.MaxWidth = 0
	noteTextArea.MaxHeight = 0

	preview := viewport.New()
	preview.SoftWrap = true

	m := &Model{
		width:          80,
		height:         24,
		contentWidth:   76,
		contentHeight:  18,
		screen:         screenHome,
		editorMode:     editMode,
		darkBackground: true,
		palette:        newPalette(true),
		newFileInput:   newFileInput,
		noteTextArea:   noteTextArea,
		noteList:       list.New(nil, list.NewDefaultDelegate(), 80, 24),
		preview:        preview,
		help:           help.New(),
	}

	m.noteList.Title = "Your notes"
	m.noteList.SetStatusBarItemName("note", "notes")
	m.noteList.SetShowHelp(false)
	m.noteList.DisableQuitKeybindings()

	m.applyTheme(true)
	return m, nil
}

func Run() error {
	m, err := NewModel()
	if err != nil {
		return err
	}

	program := tea.NewProgram(m)
	_, err = program.Run()
	return err
}

func (m *Model) Init() tea.Cmd {
	return tea.Batch(tea.RequestBackgroundColor, loadNotes())
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.BackgroundColorMsg:
		if msg.IsDark() != m.darkBackground {
			m.darkBackground = msg.IsDark()
			m.applyTheme(m.darkBackground)
		}
		return m, nil

	case tea.WindowSizeMsg:
		m.resize(msg.Width, msg.Height)
		return m, nil

	case notesLoadedMsg:
		return m.handleNotesLoaded(msg)

	case tea.KeyPressMsg:
		if handled, cmd := m.handleKey(msg); handled {
			return m, cmd
		}
	}

	switch m.screen {
	case screenNewFile:
		var cmd tea.Cmd
		m.newFileInput, cmd = m.newFileInput.Update(msg)
		return m, cmd

	case screenEditor:
		var cmd tea.Cmd
		if m.editorMode == previewMode {
			m.preview, cmd = m.preview.Update(msg)
		} else {
			before := m.noteTextArea.Value()
			m.noteTextArea, cmd = m.noteTextArea.Update(msg)
			if m.noteTextArea.Value() != before {
				m.noteDirty = true
			}
		}
		return m, cmd

	case screenList:
		var cmd tea.Cmd
		m.noteList, cmd = m.noteList.Update(msg)
		return m, cmd
	}

	return m, nil
}
