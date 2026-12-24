package app

import (
	"fmt"
	"strings"

	notestore "NoteCLI/internal/notes"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (m *Model) View() tea.View {
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		m.headerView(),
		"",
		m.bodyView(),
		"",
		m.footerView(),
	)

	view := tea.NewView(docStyle.Render(content))
	view.WindowTitle = "NoteCLI"
	view.AltScreen = true
	return view
}

func (m *Model) headerView() string {
	brand := lipgloss.NewStyle().
		Bold(true).
		Foreground(m.palette.accent).
		Render("NOTECLI")
	section := lipgloss.NewStyle().
		Foreground(m.palette.muted).
		Render("MARKDOWN VAULT")
	screen := lipgloss.NewStyle().
		Foreground(m.palette.muted).
		Render(m.screenLabel())

	return lipgloss.JoinHorizontal(lipgloss.Left, brand, "   ", section, "   ", screen)
}

func (m *Model) footerView() string {
	help := lipgloss.NewStyle().
		Foreground(m.palette.muted).
		Render(m.helpText())
	if m.statusMessage == "" {
		return help
	}

	status := lipgloss.NewStyle().
		Foreground(m.palette.accent).
		Render(m.statusMessage)
	return lipgloss.JoinVertical(lipgloss.Left, status, help)
}

func (m *Model) bodyView() string {
	if m.showHelp {
		return m.helpOverlay()
	}
	if m.confirmDelete {
		return m.deleteConfirmView()
	}

	switch m.screen {
	case screenNewFile:
		return m.newFileView()
	case screenEditor:
		return m.editorView()
	case screenList:
		return m.noteList.View()
	default:
		return m.homeView()
	}
}

func (m *Model) screenLabel() string {
	switch {
	case m.showHelp:
		return "HELP"
	case m.confirmDelete:
		return "DELETE NOTE"
	case m.screen == screenNewFile:
		return "NEW NOTE"
	case m.screen == screenEditor && m.editorMode == previewMode:
		return "PREVIEW"
	case m.screen == screenEditor:
		return "EDITOR"
	case m.screen == screenList:
		return "ALL NOTES"
	default:
		return "HOME"
	}
}

func (m *Model) helpText() string {
	if m.showHelp {
		return "Esc or ? close help"
	}

	switch m.screen {
	case screenNewFile:
		return "Enter create note  ·  Esc cancel  ·  Ctrl+Q quit"
	case screenEditor:
		if m.editorMode == previewMode {
			return "Tab edit  ·  Ctrl+S save  ·  Esc back  ·  Ctrl+Q quit"
		}
		return "Tab preview  ·  Ctrl+S save  ·  Esc close  ·  Ctrl+Q quit"
	case screenList:
		return "Enter open  ·  / filter  ·  d delete  ·  ? help  ·  Esc back"
	default:
		return "Ctrl+N new note  ·  Ctrl+L browse  ·  ? help  ·  Ctrl+Q quit"
	}
}

func (m *Model) homeView() string {
	p := m.palette
	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(p.foreground).
		Render("Your notes, in one place")
	description := lipgloss.NewStyle().
		Foreground(p.muted).
		Render("A simple Markdown workspace.")
	countLabel := "notes"
	if m.noteCount == 1 {
		countLabel = "note"
	}
	count := lipgloss.NewStyle().
		Bold(true).
		Foreground(p.accent).
		Render(fmt.Sprintf("%d %s", m.noteCount, countLabel))
	vault := lipgloss.NewStyle().
		Foreground(p.muted).
		Render("Vault  " + notestore.Dir())

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		description,
		"",
		count,
		vault,
		"",
		lipgloss.NewStyle().Foreground(p.accent).Render("Ctrl+N")+
			lipgloss.NewStyle().Foreground(p.muted).Render("  create a note"),
		lipgloss.NewStyle().Foreground(p.accent).Render("Ctrl+L")+
			lipgloss.NewStyle().Foreground(p.muted).Render("  browse your notes"),
	)

	return m.centeredPanel(content, min(76, m.contentWidth))
}

func (m *Model) newFileView() string {
	p := m.palette
	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(p.foreground).
		Render("Create a note")
	hint := lipgloss.NewStyle().
		Foreground(p.muted).
		Render("Enter a title. NoteCLI adds the .md extension.")

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		hint,
		"",
		m.newFileInput.View(),
	)
	return m.centeredPanel(content, min(64, m.contentWidth))
}

func (m *Model) centeredPanel(content string, width int) string {
	width = max(12, min(width, m.contentWidth))
	panel := panelStyle(m.palette).Width(width).Render(content)
	return lipgloss.Place(
		m.contentWidth,
		m.contentHeight,
		lipgloss.Center,
		lipgloss.Center,
		panel,
	)
}

func (m *Model) editorView() string {
	header := m.editorHeaderView()
	rule := lipgloss.NewStyle().
		Foreground(m.palette.border).
		Render(strings.Repeat("─", max(1, m.contentWidth)))
	if m.editorMode == previewMode {
		return lipgloss.JoinVertical(lipgloss.Left, header, rule, m.preview.View())
	}
	return lipgloss.JoinVertical(lipgloss.Left, header, rule, m.noteTextArea.View())
}

func (m *Model) editorHeaderView() string {
	p := m.palette
	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(p.accent).
		Render(m.noteName)
	stats := lipgloss.NewStyle().
		Foreground(p.muted).
		Render(m.editorStats())

	gap := max(1, m.contentWidth-lipgloss.Width(title)-lipgloss.Width(stats))
	return title + strings.Repeat(" ", gap) + stats
}

func (m *Model) editorStats() string {
	value := m.noteTextArea.Value()
	lines := m.noteTextArea.LineCount()
	words := len(strings.Fields(value))

	saveState := "Saved"
	if m.noteDirty {
		saveState = "Unsaved"
	} else if !m.lastSaved.IsZero() {
		saveState = "Saved " + m.lastSaved.Format("15:04")
	}

	return fmt.Sprintf("%d lines · %d words · %s", lines, words, saveState)
}

func (m *Model) deleteConfirmView() string {
	p := m.palette
	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(p.danger).
		Render("Delete this note?")
	noteName := lipgloss.NewStyle().
		Bold(true).
		Foreground(p.foreground).
		Render(m.deleteTarget.title)
	details := lipgloss.NewStyle().
		Foreground(p.muted).
		Render("This permanently removes the Markdown file.")
	actions := lipgloss.NewStyle().
		Foreground(p.accent).
		Render("Y delete   N / Esc cancel")
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		"",
		noteName,
		details,
		"",
		actions,
	)
	return m.centeredPanel(content, min(64, m.contentWidth))
}

func (m *Model) helpOverlay() string {
	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(m.palette.foreground).
		Render("Keyboard shortcuts")
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		"",
		m.help.View(noteKeys),
	)
	return m.centeredPanel(content, min(80, m.contentWidth))
}
