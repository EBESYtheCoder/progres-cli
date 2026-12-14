package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/ebesythecoder/progres-cli/internal/config"
	"github.com/ebesythecoder/progres-cli/internal/i18n"
	"github.com/ebesythecoder/progres-cli/internal/models"
)

type menuItem struct {
	id    string
	title string
	desc  string
}

func languageLabel() string {
	if i18n.Current() == i18n.FR {
		return "Français"
	}
	return "English"
}

func (m Model) menuItems() []menuItem {
	return []menuItem{
		{"grades", i18n.T("Grades"), i18n.T("Exam and make-up session grades")},
		{"cc", i18n.T("Continuous assessment"), i18n.T("Continuous assessment marks")},
		{"transcript", i18n.T("Transcript"), i18n.T("Semester results, units and credits")},
		{"deadlines", i18n.T("Deadlines"), i18n.T("Appeal deadlines for your grades")},
		{"profile", i18n.T("Profile"), i18n.T("Your information and groups")},
		{"export", i18n.T("Export PDF"), i18n.T("Save your results to a PDF file")},
		{"year", i18n.T("Switch year"), i18n.T("Choose another enrollment")},
		{"lang", i18n.T("Language") + ": " + languageLabel(), i18n.T("English / Français")},
		{"logout", i18n.T("Log out"), i18n.T("Forget the saved session")},
		{"quit", i18n.T("Quit"), i18n.T("Leave the app")},
	}
}

func (m *Model) moveMenu(delta int) {
	n := len(m.menuItems())
	if n == 0 {
		return
	}
	m.menuIdx = ((m.menuIdx+delta)%n + n) % n
	m.status = ""
}

func (m Model) updateMenu(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	items := m.menuItems()
	switch msg.String() {
	case "up", "k":
		m.moveMenu(-1)
	case "down", "j":
		m.moveMenu(1)
	case "q":
		return m, tea.Quit
	case "enter":
		if len(items) == 0 {
			return m, nil
		}
		idx := m.menuIdx % len(items)
		if idx < 0 {
			idx += len(items)
		}
		return m.activateMenu(items[idx].id)
	}
	return m, nil
}

func (m Model) activateMenu(id string) (tea.Model, tea.Cmd) {
	m.status = ""
	switch id {
	case "grades":
		m.state = stateGrades
		m.scroll = 0
	case "cc":
		m.state = stateCC
		m.scroll = 0
	case "transcript":
		m.state = stateTranscript
		m.scroll = 0
	case "deadlines":
		m.state = stateDeadlines
		m.scroll = 0
	case "profile":
		m.state = stateProfile
		m.scroll = 0
	case "export":
		if !m.snap.HasResults() {
			m.status = i18n.T("No results to export yet")
			return m, nil
		}
		path, err := m.exportPDF()
		if err != nil {
			m.status = i18n.T("Export failed") + ": " + err.Error()
		} else {
			m.status = i18n.T("Saved to") + " " + path
		}
	case "year":
		m.state = stateYear
		m.yearIdx = 0
		for i, d := range m.dias {
			if d.ID == m.snap.Enrollment.ID {
				m.yearIdx = i
				break
			}
		}
	case "lang":
		m.toggleLanguage()
		m.status = i18n.T("Language saved")
	case "logout":
		return m.logout(), nil
	case "quit":
		return m, tea.Quit
	}
	return m, nil
}

func (m *Model) toggleLanguage() {
	next := i18n.EN
	if i18n.Current() == i18n.EN {
		next = i18n.FR
	}
	i18n.Set(next)
	settings := config.LoadSettings()
	settings.Lang = string(next)
	_ = config.SaveSettings(settings)
}

func (m Model) logout() Model {
	_ = config.ClearSession()
	m.client.SetToken("")
	m.token = ""
	m.uuid = ""
	m.dias = nil
	m.snap = models.Snapshot{}
	m.pending = models.Dia{}
	m.state = stateLogin
	m.login = loginState{}
	m.status = ""
	m.scroll = 0
	m.menuIdx = 0
	m.yearIdx = 0
	return m
}

func (m Model) viewMenu() string {
	items := m.menuItems()
	header := styleAccent.Bold(true).Render(m.snap.Student.FullName())
	if d := m.snap.Enrollment; d.AnneeAcademiqueCode != "" || d.NiveauLibelleLongLt != "" {
		meta := strings.TrimSpace(d.AnneeAcademiqueCode + "  ·  " + d.NiveauLibelleLongLt)
		header += "  " + styleMuted.Render(meta)
	}

	innerW := m.panelWidth() - 8
	if innerW < 20 {
		innerW = 20
	}
	titleW := 23
	descW := innerW - titleW - 2
	if descW < 8 {
		descW = 8
	}

	var b strings.Builder
	b.WriteString(truncate(header, innerW))
	b.WriteString("\n" + divider(innerW) + "\n\n")
	for i, it := range items {
		prefix := "  "
		titleStyle := styleFg
		if i == m.menuIdx {
			prefix = styleAccent.Render("▸ ")
			titleStyle = styleSelected
		}
		b.WriteString(prefix + titleStyle.Render(fitWidth(it.title, titleW, false)) + "  " + styleMuted.Render(truncate(it.desc, descW)) + "\n")
	}
	if m.status != "" {
		b.WriteString("\n" + styleAccent2.Render(wrapText(m.status, innerW)) + "\n")
	}

	panel := stylePanel(m.panelWidth()).Render(b.String())
	help := helpBar(
		keyHint("↑/↓", i18n.T("select")),
		keyHint("Enter", i18n.T("open")),
		keyHint("q", i18n.T("quit")),
	)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center,
		lipgloss.JoinVertical(lipgloss.Center, panel, help))
}
