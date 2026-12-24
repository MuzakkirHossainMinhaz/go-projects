package app

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

var docStyle = lipgloss.NewStyle().Margin(1, 2)

type palette struct {
	foreground color.Color
	muted      color.Color
	accent     color.Color
	border     color.Color
	danger     color.Color
}

func newPalette(isDark bool) palette {
	lightDark := lipgloss.LightDark(isDark)

	return palette{
		foreground: lightDark(lipgloss.Color("#27272A"), lipgloss.Color("#FAFAFA")),
		muted:      lightDark(lipgloss.Color("#71717A"), lipgloss.Color("#A1A1AA")),
		accent:     lightDark(lipgloss.Color("#6D28D9"), lipgloss.Color("#A78BFA")),
		border:     lightDark(lipgloss.Color("#D4D4D8"), lipgloss.Color("#3F3F46")),
		danger:     lightDark(lipgloss.Color("#B91C1C"), lipgloss.Color("#F87171")),
	}
}
