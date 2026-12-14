package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/ebesythecoder/progres-cli/internal/i18n"
	"github.com/ebesythecoder/progres-cli/internal/models"
)

func sessionGrades(all []models.NoteExamen, makeup bool) []models.NoteExamen {
	var out []models.NoteExamen
	for _, g := range all {
		if g.IsMakeup() == makeup {
			out = append(out, g)
		}
	}
	return out
}

func (m Model) gradesBody() string {
	if len(m.snap.Exams) == 0 {
		return styleMuted.Render(i18n.T("No exam grades published yet"))
	}
	cols := []Column{
		{Header: i18n.T("Subject"), Width: 36},
		{Header: i18n.T("Coef."), Width: 6, Right: true},
		{Header: i18n.T("Grade"), Width: 12, Right: true},
	}
	var out strings.Builder
	for _, makeup := range []bool{false, true} {
		grades := sessionGrades(m.snap.Exams, makeup)
		if len(grades) == 0 {
			continue
		}
		if out.Len() > 0 {
			out.WriteString("\n")
		}
		title := i18n.T("Session 1")
		if makeup {
			title = i18n.T("Make-up")
		}
		out.WriteString(styleAccent.Bold(true).Render(title))
		if avg, n := models.SessionAverage(m.snap.Exams, makeup); n > 0 {
			out.WriteString("  " + styleMuted.Render(
				fmt.Sprintf("%s: %.2f/20 (%d %s)", i18n.T("Estimated average"), avg, n, i18n.T("graded")),
			))
		}
		out.WriteString("\n\n")

		rows := make([][]string, 0, len(grades))
		for _, g := range grades {
			gradeText := i18n.T("Not graded")
			if g.Grade != nil {
				gradeText = fmt.Sprintf("%.2f", *g.Grade)
			}
			rows = append(rows, []string{g.Subject, formatNum(g.Coeff), gradeText})
		}
		out.WriteString(RenderTable(cols, rows, func(r, c int, _ string) lipgloss.Style {
			if c != 2 {
				return styleFg
			}
			if grades[r].Grade == nil {
				return styleMuted
			}
			return gradeStyle(*grades[r].Grade)
		}))
		out.WriteString("\n")
	}
	return strings.TrimRight(out.String(), "\n")
}

func (m Model) ccBody() string {
	if len(m.snap.Continuous) == 0 {
		return styleMuted.Render(i18n.T("No continuous assessment published yet"))
	}
	cols := []Column{
		{Header: i18n.T("Subject"), Width: 36},
		{Header: i18n.T("Coef."), Width: 6, Right: true},
		{Header: i18n.T("Grade"), Width: 12, Right: true},
	}
	rows := make([][]string, 0, len(m.snap.Continuous))
	for _, cc := range m.snap.Continuous {
		gradeText := i18n.T("Not graded")
		if cc.Grade != nil {
			gradeText = fmt.Sprintf("%.2f", *cc.Grade)
		}
		rows = append(rows, []string{cc.Subject, formatNum(cc.Coeff), gradeText})
	}
	return RenderTable(cols, rows, func(r, c int, _ string) lipgloss.Style {
		if c != 2 {
			return styleFg
		}
		if m.snap.Continuous[r].Grade == nil {
			return styleMuted
		}
		return gradeStyle(*m.snap.Continuous[r].Grade)
	})
}
