package app

import (
	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func panelStyle(p palette) lipgloss.Style {
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(p.border).
		Foreground(p.foreground).
		Padding(1, 2)
}

func textInputStyles(p palette) textinput.Styles {
	styles := textinput.DefaultDarkStyles()
	styles.Focused.Text = lipgloss.NewStyle().Foreground(p.foreground)
	styles.Focused.Placeholder = lipgloss.NewStyle().Foreground(p.muted)
	styles.Focused.Suggestion = lipgloss.NewStyle().Foreground(p.muted)
	styles.Focused.Prompt = lipgloss.NewStyle().Foreground(p.accent).Bold(true)

	styles.Blurred.Text = lipgloss.NewStyle().Foreground(p.muted)
	styles.Blurred.Placeholder = lipgloss.NewStyle().Foreground(p.muted)
	styles.Blurred.Suggestion = lipgloss.NewStyle().Foreground(p.muted)
	styles.Blurred.Prompt = lipgloss.NewStyle().Foreground(p.accent)

	styles.Cursor.Color = p.accent
	styles.Cursor.Shape = tea.CursorBlock
	styles.Cursor.Blink = true
	return styles
}

func textAreaStyles(p palette) textarea.Styles {
	styles := textarea.DefaultDarkStyles()
	styles.Focused.Base = lipgloss.NewStyle()
	styles.Focused.Text = lipgloss.NewStyle().Foreground(p.foreground)
	styles.Focused.Prompt = lipgloss.NewStyle().Foreground(p.accent)
	styles.Focused.Placeholder = lipgloss.NewStyle().Foreground(p.muted)
	styles.Focused.CursorLine = lipgloss.NewStyle().Foreground(p.foreground)
	styles.Focused.CursorLineNumber = lipgloss.NewStyle().Foreground(p.accent)
	styles.Focused.EndOfBuffer = lipgloss.NewStyle().Foreground(p.muted)
	styles.Focused.Selection = lipgloss.NewStyle().
		Foreground(p.foreground).
		Background(p.accent)

	styles.Blurred.Base = lipgloss.NewStyle()
	styles.Blurred.Text = lipgloss.NewStyle().Foreground(p.muted)
	styles.Blurred.Prompt = lipgloss.NewStyle().Foreground(p.accent)
	styles.Blurred.Placeholder = lipgloss.NewStyle().Foreground(p.muted)
	styles.Blurred.CursorLine = lipgloss.NewStyle().Foreground(p.muted)
	styles.Blurred.CursorLineNumber = lipgloss.NewStyle().Foreground(p.accent)
	styles.Blurred.EndOfBuffer = lipgloss.NewStyle().Foreground(p.muted)
	styles.Blurred.Selection = lipgloss.NewStyle().
		Foreground(p.foreground).
		Background(p.accent)

	styles.Cursor.Color = p.accent
	styles.Cursor.Shape = tea.CursorBlock
	styles.Cursor.Blink = true
	return styles
}

func noteItemStyles(p palette) list.DefaultItemStyles {
	styles := list.NewDefaultItemStyles(true)
	styles.NormalTitle = lipgloss.NewStyle().
		Foreground(p.foreground).
		PaddingLeft(2)
	styles.NormalDesc = styles.NormalTitle.Copy().Foreground(p.muted)
	styles.SelectedTitle = lipgloss.NewStyle().
		Bold(true).
		Foreground(p.accent).
		PaddingLeft(2)
	styles.SelectedDesc = styles.SelectedTitle.Copy().
		Bold(false).
		Foreground(p.muted)
	styles.DimmedTitle = lipgloss.NewStyle().
		Foreground(p.muted).
		PaddingLeft(2)
	styles.DimmedDesc = styles.DimmedTitle.Copy()
	styles.FilterMatch = lipgloss.NewStyle().Bold(true).Underline(true)
	return styles
}

func noteListStyles(p palette) list.Styles {
	styles := list.DefaultStyles(true)
	styles.TitleBar = lipgloss.NewStyle().PaddingLeft(1).MarginBottom(1)
	styles.Title = lipgloss.NewStyle().
		Bold(true).
		Foreground(p.accent)
	styles.Spinner = lipgloss.NewStyle().Foreground(p.accent)
	styles.Filter = textInputStyles(p)
	styles.DefaultFilterCharacterMatch = lipgloss.NewStyle().Bold(true).Underline(true)

	styles.StatusBar = lipgloss.NewStyle().
		Foreground(p.muted).
		Padding(0, 0, 1, 1)
	styles.StatusEmpty = lipgloss.NewStyle().Foreground(p.muted)
	styles.StatusBarActiveFilter = lipgloss.NewStyle().Foreground(p.foreground)
	styles.StatusBarFilterCount = lipgloss.NewStyle().Foreground(p.muted)
	styles.NoItems = lipgloss.NewStyle().Foreground(p.muted)

	styles.PaginationStyle = lipgloss.NewStyle().PaddingLeft(1)
	styles.HelpStyle = lipgloss.NewStyle().Padding(1, 0, 0, 1)
	styles.ArabicPagination = lipgloss.NewStyle().Foreground(p.muted)
	styles.ActivePaginationDot = lipgloss.NewStyle().
		Foreground(p.accent).
		SetString("•")
	styles.InactivePaginationDot = lipgloss.NewStyle().
		Foreground(p.muted).
		SetString("•")
	styles.DividerDot = lipgloss.NewStyle().
		Foreground(p.muted).
		SetString(" · ")
	return styles
}

func helpStyles(p palette) help.Styles {
	styles := help.DefaultDarkStyles()
	styles.ShortKey = lipgloss.NewStyle().Foreground(p.accent).Bold(true)
	styles.ShortDesc = lipgloss.NewStyle().Foreground(p.foreground)
	styles.ShortSeparator = lipgloss.NewStyle().Foreground(p.muted)
	styles.Ellipsis = lipgloss.NewStyle().Foreground(p.muted)
	styles.FullKey = lipgloss.NewStyle().Foreground(p.accent).Bold(true)
	styles.FullDesc = lipgloss.NewStyle().Foreground(p.foreground)
	styles.FullSeparator = lipgloss.NewStyle().Foreground(p.muted)
	return styles
}
