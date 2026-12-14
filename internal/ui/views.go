package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/ebesythecoder/progres-cli/internal/i18n"
)

func (m Model) viewLoading() string {
	text := m.loading
	if text == "" {
		text = i18n.T("Loading…")
	}
	content := styleAccent.Bold(true).Render("progres") + "\n\n" + styleFg.Render(text)
	box := stylePanel(44).Render(content)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

func (m Model) viewError() string {
	msg := ""
	if m.err != nil {
		msg = m.err.Error()
	}
	boxWidth := 62
	if m.width-10 < boxWidth {
		boxWidth = m.width - 10
	}
	if boxWidth < 30 {
		boxWidth = 30
	}
	inner := boxWidth - 4
	content := styleDanger.Bold(true).Render(i18n.T("Something went wrong")) + "\n\n" +
		styleFg.Render(wrapText(msg, inner)) + "\n\n" +
		styleMuted.Render(i18n.T("Press Enter to retry, Esc to go back"))
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorDanger).
		Padding(1, 2).
		Width(boxWidth).
		Render(content)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

// viewContent renders a scrollable data screen: title, divider, visible body
// lines and the help bar with a scroll percentage.
func (m Model) viewContent(title, body string) string {
	panelW := m.panelWidth()
	innerW := panelW - 8
	if innerW < 20 {
		innerW = 20
	}

	lines := strings.Split(body, "\n")
	visible := m.visibleHeight()
	start := m.scroll
	if maxStart := len(lines) - visible; start > maxStart {
		start = maxStart
	}
	if start < 0 {
		start = 0
	}
	end := start + visible
	if end > len(lines) {
		end = len(lines)
	}
	shown := strings.Join(lines[start:end], "\n")

	content := styleAccent.Bold(true).Render(truncate(title, innerW)) + "\n" +
		divider(innerW) + "\n\n" + shown
	panel := stylePanel(panelW).Render(content)

	help := helpBar(
		keyHint("↑/↓ j/k", i18n.T("scroll")),
		keyHint("PgUp/PgDn", i18n.T("page")),
		keyHint("Esc", i18n.T("back")),
		keyHint("q", i18n.T("quit")),
	)
	if len(lines) > visible {
		pct := int(float64(start) / float64(len(lines)-visible) * 100)
		help += "  " + styleMuted.Render(fmt.Sprintf("%d%%", pct))
	}

	return lipgloss.PlaceHorizontal(m.width, lipgloss.Center,
		lipgloss.JoinVertical(lipgloss.Left, panel, help))
}
