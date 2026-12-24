package app

import (
	"charm.land/bubbles/v2/list"
	"charm.land/lipgloss/v2"
)

func (m *Model) resize(width, height int) {
	m.width = max(width, 20)
	m.height = max(height, 10)

	frameX, frameY := docStyle.GetFrameSize()
	m.contentWidth = max(12, m.width-frameX)
	m.contentHeight = max(3, m.height-frameY-4)

	m.newFileInput.SetWidth(max(12, min(44, m.contentWidth-14)))
	m.noteTextArea.SetWidth(m.contentWidth)
	m.noteTextArea.SetHeight(max(2, m.contentHeight-2))
	m.noteList.SetSize(m.contentWidth, m.contentHeight)
	m.noteList.Styles.Title = m.noteList.Styles.Title.Width(max(10, m.contentWidth-2))
	m.noteList.Styles.TitleBar = m.noteList.Styles.TitleBar.Width(m.contentWidth)
	m.noteList.Styles.StatusBar = m.noteList.Styles.StatusBar.Width(m.contentWidth)
	m.noteList.Styles.HelpStyle = m.noteList.Styles.HelpStyle.Width(m.contentWidth)
	m.noteList.Styles.PaginationStyle = m.noteList.Styles.PaginationStyle.Width(m.contentWidth)
	m.preview.SetWidth(m.contentWidth)
	m.preview.SetHeight(max(2, m.contentHeight-2))
	m.help.SetWidth(max(10, m.contentWidth-8))

	if m.screen == screenEditor && m.editorMode == previewMode {
		m.refreshPreview()
	}
}

func (m *Model) applyTheme(isDark bool) {
	m.darkBackground = isDark
	m.palette = newPalette(isDark)
	p := m.palette

	m.newFileInput.SetStyles(textInputStyles(p))
	m.noteTextArea.SetStyles(textAreaStyles(p))

	m.noteList.Styles = noteListStyles(p)
	m.noteList.FilterInput.SetStyles(textInputStyles(p))
	delegate := list.NewDefaultDelegate()
	delegate.Styles = noteItemStyles(p)
	m.noteList.SetDelegate(delegate)
	m.noteList.Paginator.ActiveDot = m.noteList.Styles.ActivePaginationDot.String()
	m.noteList.Paginator.InactiveDot = m.noteList.Styles.InactivePaginationDot.String()

	m.help.Styles = helpStyles(p)
	m.preview.Style = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(p.accent).
		Padding(0, 1)

	m.resize(m.width, m.height)
}

func (m *Model) openHelp() {
	m.showHelp = true
	m.help.ShowAll = true
}

func (m *Model) closeHelp() {
	m.showHelp = false
	m.help.ShowAll = false
}
