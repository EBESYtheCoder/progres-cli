package ui

import (
	"errors"
	"strings"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/ebesythecoder/progres-cli/internal/i18n"
)

type loginState struct {
	fields [2]string // 0: student ID, 1: password
	focus  int
	err    error
}

func (m Model) updateLogin(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+l":
		m.toggleLanguage()
		m.login.err = nil
		return m, nil
	case "tab":
		m.login.focus = (m.login.focus + 1) % len(m.login.fields)
		return m, nil
	case "shift+tab":
		m.login.focus = (m.login.focus + len(m.login.fields) - 1) % len(m.login.fields)
		return m, nil
	case "ctrl+u":
		m.login.fields[m.login.focus] = ""
		return m, nil
	case "backspace":
		field := &m.login.fields[m.login.focus]
		runes := []rune(*field)
		if len(runes) > 0 {
			*field = string(runes[:len(runes)-1])
		}
		return m, nil
	case "enter":
		if strings.TrimSpace(m.login.fields[0]) == "" {
			m.login.err = errors.New(i18n.T("Enter your student ID and password"))
			return m, nil
		}
		if m.login.focus == 0 {
			m.login.focus = 1
			return m, nil
		}
		if m.login.fields[1] == "" {
			m.login.err = errors.New(i18n.T("Enter your student ID and password"))
			return m, nil
		}
		m.login.err = nil
		m.state = stateLoading
		m.loading = i18n.T("Logging in…")
		return m, m.loginCmd()
	}
	if msg.Type == tea.KeyRunes || msg.Type == tea.KeySpace {
		text := string(msg.Runes)
		if msg.Type == tea.KeySpace {
			text = " "
		}
		if m.login.focus == 1 && utf8.RuneCountInString(m.login.fields[1])+utf8.RuneCountInString(text) > 128 {
			return m, nil
		}
		m.login.fields[m.login.focus] += text
		m.login.err = nil
	}
	return m, nil
}

func (m Model) viewLogin() string {
	const boxWidth = 46
	var b strings.Builder

	b.WriteString(styleAccent.Bold(true).Render("progres"))
	b.WriteString("  " + styleMuted.Render(Version))
	b.WriteString("\n")
	b.WriteString(styleMuted.Render(i18n.T("PROGRES results in your terminal")))
	b.WriteString("\n\n")

	b.WriteString(styleMuted.Render(i18n.T("Student ID (matricule)")) + "\n")
	b.WriteString(m.renderInput(m.login.fields[0], m.login.focus == 0, boxWidth, false))
	b.WriteString("\n\n")
	b.WriteString(styleMuted.Render(i18n.T("Password")) + "\n")
	b.WriteString(m.renderInput(m.login.fields[1], m.login.focus == 1, boxWidth, true))
	b.WriteString("\n")

	if m.login.err != nil {
		b.WriteString("\n" + styleDanger.Render(wrapText(m.login.err.Error(), boxWidth)) + "\n")
	}

	panel := stylePanel(boxWidth).Render(b.String())
	help := helpBar(
		keyHint("Tab", i18n.T("next field")),
		keyHint("Enter", i18n.T("Log in")),
		keyHint("Ctrl+L", i18n.T("switch language")),
		keyHint("Ctrl+C", i18n.T("quit")),
	)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center,
		lipgloss.JoinVertical(lipgloss.Center, panel, help))
}

// renderInput renders one bordered input field. Password values are masked.
func (m Model) renderInput(value string, focused bool, width int, masked bool) string {
	display := value
	if masked {
		display = strings.Repeat("•", utf8.RuneCountInString(value))
	}
	if focused {
		display += "▌"
	}
	border := colorBorder
	if focused {
		border = colorAccent
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(border).
		Padding(0, 1).
		Width(width).
		Render(display)
}
