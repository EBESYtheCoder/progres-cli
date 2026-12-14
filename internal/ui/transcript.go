package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/ebesythecoder/progres-cli/internal/i18n"
)

func (m Model) transcriptBody() string {
	var out strings.Builder
	if len(m.snap.Transcript) == 0 {
		out.WriteString(styleMuted.Render(i18n.T("No transcript published yet")))
	}

	for pi, period := range m.snap.Transcript {
		if pi > 0 {
			out.WriteString("\n\n")
		}
		out.WriteString(styleAccent2.Bold(true).Render(period.Label))
		out.WriteString("   " + styleMuted.Render(fmt.Sprintf("%s: %.2f/20", i18n.T("Average"), period.Average)))
		out.WriteString("   " + styleMuted.Render(fmt.Sprintf("%s: %s", i18n.T("Credits earned"), formatNum(period.CreditsEarned))))
		out.WriteString("\n" + divider(66) + "\n")

		if len(period.Units) == 0 {
			out.WriteString(styleMuted.Render(i18n.T("No grades published")) + "\n")
		}
		for ui, unit := range period.Units {
			if ui > 0 {
				out.WriteString("\n")
			}
			unitTitle := styleBold.Render(truncate(unit.Label, 36))
			if unit.Nature != "" {
				unitTitle += " " + styleMuted.Render("("+truncate(unit.Nature, 18)+")")
			}
			meta := fmt.Sprintf("%s %s/%s", i18n.T("Credits"), formatNum(unit.CreditsEarned), formatNum(unit.Credits))
			out.WriteString(unitTitle + "  " + gradeStyle(unit.Average).Render(fmt.Sprintf("%.2f/20", unit.Average)) + "  " + styleMuted.Render(meta) + "\n")

			if len(unit.Subjects) == 0 {
				continue
			}
			cols := []Column{
				{Header: i18n.T("Subject"), Width: 34},
				{Header: i18n.T("Coef."), Width: 6, Right: true},
				{Header: i18n.T("Average"), Width: 8, Right: true},
				{Header: i18n.T("Credits"), Width: 8, Right: true},
			}
			rows := make([][]string, 0, len(unit.Subjects))
			for _, subj := range unit.Subjects {
				rows = append(rows, []string{
					subj.Subject,
					formatNum(subj.Coefficient),
					fmt.Sprintf("%.2f", subj.Average),
					formatNum(subj.CreditsEarned),
				})
			}
			out.WriteString(RenderTable(cols, rows, func(r, c int, _ string) lipgloss.Style {
				if c == 2 {
					return gradeStyle(unit.Subjects[r].Average)
				}
				return styleFg
			}) + "\n")
		}
	}

	if annual, ok := m.snap.LatestAnnual(); ok {
		if out.Len() > 0 {
			out.WriteString("\n")
		}
		out.WriteString(styleAccent2.Bold(true).Render(i18n.T("Annual summary")) + "\n")
		out.WriteString(fmt.Sprintf("%s: %.2f/20   %s: %s   %s: %s",
			i18n.T("Average"), annual.Average,
			i18n.T("Credits earned"), formatNum(annual.CreditsEarned),
			i18n.T("Jury decision"), annual.DecisionFr))
	} else if len(m.snap.Transcript) > 0 {
		out.WriteString("\n" + styleMuted.Render(i18n.T("No annual summary yet")))
	}
	return strings.TrimRight(out.String(), "\n")
}
