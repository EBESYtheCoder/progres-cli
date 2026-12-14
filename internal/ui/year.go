package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/ebesythecoder/progres-cli/internal/i18n"
)

func (m *Model) moveYear(delta int) {
	if len(m.dias) == 0 {
		return
	}
	n := len(m.dias)
	m.yearIdx = ((m.yearIdx+delta)%n + n) % n
}

func (m Model) updateYear(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		m.moveYear(-1)
	case "down", "j":
		m.moveYear(1)
	case "enter":
		if len(m.dias) == 0 {
			return m, nil
		}
		if m.yearIdx < 0 || m.yearIdx >= len(m.dias) {
			m.yearIdx = 0
		}
		selected := m.dias[m.yearIdx]
		m.pending = selected
		m.state = stateLoading
		m.loading = i18n.T("Loading…")
		return m, m.loadYearCmd(selected)
	case "esc":
		if len(m.dias) == 0 {
			return m.logout(), nil
		}
		if m.snap.Enrollment.ID != 0 {
			m.state = stateMenu
			m.scroll = 0
		}
	case "q":
		return m, tea.Quit
	}
	return m, nil
}

func (m Model) viewYear() string {
	var b strings.Builder

	if name := m.snap.Student.FullName(); name != "" {
		b.WriteString(styleAccent.Bold(true).Render(name) + "\n\n")
	}
	if len(m.dias) == 0 {
		b.WriteString(styleMuted.Render(i18n.T("no enrollment found")))
	}

	for i, d := range m.dias {
		selected := i == m.yearIdx
		prefix := "  "
		titleStyle := styleFg
		if selected {
			prefix = styleAccent.Render("▸ ")
			titleStyle = styleAccent.Bold(true)
		}
		year := d.AnneeAcademiqueCode
		if year == "" {
			year = fmt.Sprintf("#%d", d.ID)
		}
		line := prefix + titleStyle.Render(year)
		if d.NiveauLibelleLongLt != "" {
			line += "  " + styleMuted.Render(d.NiveauLibelleLongLt)
		}
		b.WriteString(line + "\n")

		detail := strings.Join(nonEmpty(d.LlEtablissementLatin, d.OfLlFiliere, d.OfLlSpecialite), "  ·  ")
		if detail != "" {
			b.WriteString("    " + styleMuted.Render(truncate(detail, m.panelWidth()-10)) + "\n")
		}
	}

	panel := stylePanel(m.panelWidth()).Render(
		styleAccent.Bold(true).Render(i18n.T("Choose an academic year")) + "\n" +
			divider(m.panelWidth()-8) + "\n\n" +
			b.String(),
	)

	helpParts := []string{
		keyHint("↑/↓", i18n.T("select")),
		keyHint("Enter", i18n.T("open")),
		keyHint("q", i18n.T("quit")),
	}
	if m.snap.Enrollment.ID != 0 {
		helpParts = append(helpParts, keyHint("Esc", i18n.T("back")))
	}
	help := helpBar(helpParts...)

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center,
		lipgloss.JoinVertical(lipgloss.Center, panel, help))
}
