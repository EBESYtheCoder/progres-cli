package ui

import (
	"strings"

	"github.com/ebesythecoder/progres-cli/internal/i18n"
)

func (m Model) profileBody() string {
	var out strings.Builder
	inner := m.panelWidth() - 8
	if inner < 30 {
		inner = 30
	}
	valueWidth := inner - 24
	if valueWidth < 16 {
		valueWidth = 16
	}

	line := func(label, value string) string {
		value = strings.TrimSpace(value)
		if value == "" {
			return ""
		}
		parts := strings.Split(wrapText(value, valueWidth), "\n")
		var b strings.Builder
		b.WriteString(styleMuted.Render(fitWidth(label, 22, false)) + "  " + styleFg.Render(parts[0]) + "\n")
		for _, p := range parts[1:] {
			b.WriteString(strings.Repeat(" ", 24) + styleFg.Render(p) + "\n")
		}
		return b.String()
	}

	var student strings.Builder
	student.WriteString(line(i18n.T("Name"), m.snap.Student.FullName()))
	student.WriteString(line(i18n.T("Date of birth"), m.snap.Student.DateNaissance))
	student.WriteString(line(i18n.T("Place of birth"), m.snap.Student.LieuNaissance))
	if student.Len() > 0 {
		out.WriteString(styleAccent2.Bold(true).Render(i18n.T("Student")) + "\n")
		out.WriteString(student.String() + "\n")
	}

	d := m.snap.Enrollment
	var enrollment strings.Builder
	enrollment.WriteString(line(i18n.T("Academic year"), d.AnneeAcademiqueCode))
	enrollment.WriteString(line(i18n.T("Registration number"), d.NumeroInscription))
	enrollment.WriteString(line(i18n.T("Institution"), d.LlEtablissementLatin))
	enrollment.WriteString(line(i18n.T("Cycle"), d.RefLibelleCycle))
	enrollment.WriteString(line(i18n.T("Level"), d.NiveauLibelleLongLt))
	enrollment.WriteString(line(i18n.T("Program"), d.OfLlFiliere))
	enrollment.WriteString(line(i18n.T("Specialty"), d.OfLlSpecialite))
	if enrollment.Len() > 0 {
		out.WriteString(styleAccent2.Bold(true).Render(i18n.T("Enrollment")) + "\n")
		out.WriteString(enrollment.String() + "\n")
	}

	out.WriteString(styleAccent2.Bold(true).Render(i18n.T("Groups")) + "\n")
	if len(m.snap.Groups) == 0 {
		out.WriteString(styleMuted.Render(i18n.T("No groups found")) + "\n")
	}
	for _, g := range m.snap.Groups {
		parts := nonEmpty(g.Section, g.Group)
		if len(parts) == 0 {
			continue
		}
		period := g.Period
		if period == "" {
			period = "—"
		}
		out.WriteString(styleMuted.Render(fitWidth(period, 22, false)) + "  " + styleFg.Render(strings.Join(parts, "  ·  ")) + "\n")
	}

	return strings.TrimRight(out.String(), "\n")
}
