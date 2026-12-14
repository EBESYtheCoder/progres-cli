package ui

import "github.com/charmbracelet/lipgloss"

// Colour palette: a calm teal accent on a dark terminal-friendly theme.
var (
	colorAccent  = lipgloss.Color("#2DD4BF")
	colorAccent2 = lipgloss.Color("#FBBF24")
	colorFg      = lipgloss.Color("#E5E7EB")
	colorMuted   = lipgloss.Color("#9CA3AF")
	colorBorder  = lipgloss.Color("#4B5563")
	colorDanger  = lipgloss.Color("#F87171")
	colorSuccess = lipgloss.Color("#4ADE80")
	colorSurface = lipgloss.Color("#1F2937")
)

var (
	styleAccent   = lipgloss.NewStyle().Foreground(colorAccent)
	styleAccent2  = lipgloss.NewStyle().Foreground(colorAccent2)
	styleFg       = lipgloss.NewStyle().Foreground(colorFg)
	styleMuted    = lipgloss.NewStyle().Foreground(colorMuted)
	styleBold     = lipgloss.NewStyle().Bold(true)
	styleDanger   = lipgloss.NewStyle().Foreground(colorDanger)
	styleSuccess  = lipgloss.NewStyle().Foreground(colorSuccess)
	styleSelected = lipgloss.NewStyle().Foreground(colorAccent).Bold(true)
)

func gradeStyle(score float64) lipgloss.Style {
	if score < 10 {
		return styleDanger
	}
	return styleSuccess
}
