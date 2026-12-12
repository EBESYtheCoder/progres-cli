// Package pdf renders a PROGRES results snapshot as a printable PDF report.
package pdf

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"

	"github.com/ebesythecoder/progres-cli/internal/i18n"
	"github.com/ebesythecoder/progres-cli/internal/models"
)

const (
	pageWidth    = 210.0
	margin       = 15.0
	contentWidth = pageWidth - 2*margin
	bottomMargin = 18.0
)

var (
	colorInk     = [3]int{17, 24, 39}
	colorMuted   = [3]int{107, 114, 128}
	colorAccent  = [3]int{13, 148, 136}
	colorLine    = [3]int{209, 213, 219}
	colorSurface = [3]int{243, 244, 246}
	colorDanger  = [3]int{220, 38, 38}
)

// Filename returns a safe PDF filename for an enrollment, such as
// "releve_2025-2026_L3.pdf".
func Filename(d models.Dia) string {
	parts := []string{"releve"}
	if year := sanitize(d.AnneeAcademiqueCode); year != "" {
		parts = append(parts, year)
	}
	if level := sanitize(d.CodeNiveau); level != "" {
		parts = append(parts, level)
	}
	return strings.Join(parts, "_") + ".pdf"
}

func sanitize(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range s {
		letter := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
		digit := r >= '0' && r <= '9'
		if letter || digit || r == '_' || r == '-' {
			b.WriteRune(r)
			dash = false
		} else if b.Len() > 0 && !dash {
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.Trim(b.String(), "-_")
}

type reporter struct {
	doc   *fpdf.Fpdf
	tr    func(string) string
	pageH float64
}

type cell struct {
	text  string
	width float64
	align string
	color *[3]int
}

func colorPtr(c [3]int) *[3]int { return &c }

// WriteFile builds the PDF report for snap and writes it to path.
func WriteFile(path string, snap models.Snapshot, generatedAt time.Time) error {
	doc := fpdf.New("P", "mm", "A4", "")
	doc.SetMargins(margin, margin, margin)
	doc.SetAutoPageBreak(true, bottomMargin)
	doc.AliasNbPages("{nb}")
	tr := doc.UnicodeTranslatorFromDescriptor("")
	doc.SetTitle(i18n.T("Grade Transcript"), true)
	doc.SetCreator("progres-cli", true)

	doc.SetFooterFunc(func() {
		doc.SetY(-12)
		doc.SetFont("Helvetica", "", 8)
		doc.SetTextColor(colorMuted[0], colorMuted[1], colorMuted[2])
		footer := fmt.Sprintf("%s - %s %d / {nb}", i18n.T("Grade Transcript"), i18n.T("Page"), doc.PageNo())
		doc.CellFormat(0, 5, tr(footer), "", 0, "C", false, 0, "")
	})

	_, pageH := doc.GetPageSize()
	r := &reporter{doc: doc, tr: tr, pageH: pageH}

	doc.AddPage()
	r.drawHeader(snap, generatedAt)
	r.drawTranscript(snap)
	r.drawAnnual(snap)
	r.drawExams(snap)
	r.drawContinuous(snap)

	return doc.OutputFileAndClose(path)
}

func (r *reporter) ensure(height float64) {
	if r.doc.GetY()+height > r.pageH-bottomMargin {
		r.doc.AddPage()
	}
}

// fit translates s for the PDF core fonts and shortens it with "..." when it
// is wider than width.
func (r *reporter) fit(s string, width float64) string {
	text := r.tr(s)
	if r.doc.GetStringWidth(text) <= width {
		return text
	}
	runes := []rune(text)
	for len(runes) > 0 && r.doc.GetStringWidth(string(runes)+"...") > width {
		runes = runes[:len(runes)-1]
	}
	return string(runes) + "..."
}

func (r *reporter) text(s string, size float64, color [3]int) {
	r.doc.SetFont("Helvetica", "", size)
	r.doc.SetTextColor(color[0], color[1], color[2])
	r.doc.CellFormat(contentWidth, 6, r.fit(s, contentWidth), "", 1, "L", false, 0, "")
}

// tableRow draws one row of cells starting at the left margin and moves the
// cursor below it.
func (r *reporter) tableRow(cells []cell, height float64, bold, fill bool, base [3]int, size float64) {
	doc := r.doc
	style := ""
	if bold {
		style = "B"
	}
	doc.SetFont("Helvetica", style, size)
	y := doc.GetY()
	if fill {
		doc.SetFillColor(colorSurface[0], colorSurface[1], colorSurface[2])
		doc.Rect(margin, y, contentWidth, height, "F")
	}
	x := margin
	for _, c := range cells {
		col := base
		if c.color != nil {
			col = *c.color
		}
		doc.SetTextColor(col[0], col[1], col[2])
		doc.SetXY(x+1, y)
		doc.CellFormat(c.width-2, height, r.fit(c.text, c.width-2), "", 0, c.align, false, 0, "")
		x += c.width
	}
	doc.SetXY(margin, y+height)
}

func (r *reporter) section(title string) {
	doc := r.doc
	r.ensure(16)
	doc.Ln(2)
	doc.SetFont("Helvetica", "B", 12)
	doc.SetTextColor(colorAccent[0], colorAccent[1], colorAccent[2])
	doc.CellFormat(contentWidth, 7, r.fit(title, contentWidth), "", 1, "L", false, 0, "")
	doc.SetDrawColor(colorLine[0], colorLine[1], colorLine[2])
	doc.SetLineWidth(0.2)
	doc.Line(margin, doc.GetY(), margin+contentWidth, doc.GetY())
	doc.Ln(2)
}

func (r *reporter) drawHeader(snap models.Snapshot, generatedAt time.Time) {
	doc := r.doc
	doc.SetFont("Helvetica", "B", 20)
	doc.SetTextColor(colorAccent[0], colorAccent[1], colorAccent[2])
	doc.CellFormat(contentWidth, 10, r.fit(i18n.T("Grade Transcript"), contentWidth), "", 1, "L", false, 0, "")

	if snap.Enrollment.LlEtablissementLatin != "" {
		doc.SetFont("Helvetica", "", 10)
		doc.SetTextColor(colorMuted[0], colorMuted[1], colorMuted[2])
		doc.CellFormat(contentWidth, 5, r.fit(snap.Enrollment.LlEtablissementLatin, contentWidth), "", 1, "L", false, 0, "")
	}
	doc.SetDrawColor(colorAccent[0], colorAccent[1], colorAccent[2])
	doc.SetLineWidth(0.6)
	y := doc.GetY() + 1
	doc.Line(margin, y, margin+contentWidth, y)
	doc.SetXY(margin, y+4)

	rows := [][2]string{
		{i18n.T("Student"), snap.Student.FullName()},
		{i18n.T("Registration number"), snap.Enrollment.NumeroInscription},
		{i18n.T("Academic year"), snap.Enrollment.AnneeAcademiqueCode},
		{i18n.T("Level"), snap.Enrollment.NiveauLibelleLongLt},
		{i18n.T("Program"), snap.Enrollment.OfLlFiliere},
		{i18n.T("Specialty"), snap.Enrollment.OfLlSpecialite},
		{i18n.T("Generated on"), generatedAt.Format("02/01/2006 15:04")},
	}
	for _, row := range rows {
		if strings.TrimSpace(row[1]) == "" {
			continue
		}
		doc.SetFont("Helvetica", "", 9)
		doc.SetTextColor(colorMuted[0], colorMuted[1], colorMuted[2])
		doc.CellFormat(45, 6, r.fit(row[0], 43), "", 0, "L", false, 0, "")
		doc.SetFont("Helvetica", "B", 9)
		doc.SetTextColor(colorInk[0], colorInk[1], colorInk[2])
		doc.CellFormat(contentWidth-45, 6, r.fit(row[1], contentWidth-47), "", 1, "L", false, 0, "")
	}
	doc.Ln(2)
}

func (r *reporter) drawTranscript(snap models.Snapshot) {
	r.section(i18n.T("Transcript"))
	if len(snap.Transcript) == 0 {
		r.text(i18n.T("No transcript published"), 10, colorMuted)
		return
	}

	doc := r.doc
	for _, period := range snap.Transcript {
		r.ensure(18)
		y := doc.GetY()
		doc.SetFillColor(colorSurface[0], colorSurface[1], colorSurface[2])
		doc.Rect(margin, y, contentWidth, 9, "F")

		doc.SetFont("Helvetica", "B", 11)
		doc.SetTextColor(colorInk[0], colorInk[1], colorInk[2])
		doc.SetXY(margin+2, y+1.5)
		doc.CellFormat(80, 6, r.fit(period.Label, 78), "", 0, "L", false, 0, "")

		summary := fmt.Sprintf("%s: %.2f/20   %s: %s", i18n.T("Average"), period.Average, i18n.T("Credits"), formatNum(period.CreditsEarned))
		doc.SetFont("Helvetica", "", 9)
		doc.SetXY(margin+82, y+1.5)
		doc.CellFormat(contentWidth-84, 6, r.fit(summary, contentWidth-86), "", 0, "R", false, 0, "")
		doc.SetXY(margin, y+11)

		if len(period.Units) == 0 {
			r.text(i18n.T("No grades published"), 9, colorMuted)
		}
		for _, unit := range period.Units {
			r.ensure(16)
			title := unit.Label
			if unit.Nature != "" {
				title += " (" + unit.Nature + ")"
			}
			doc.SetFont("Helvetica", "B", 9)
			doc.SetTextColor(colorInk[0], colorInk[1], colorInk[2])
			doc.CellFormat(100, 6, r.fit(title, 98), "", 0, "L", false, 0, "")
			meta := fmt.Sprintf("%s %.2f/20  %s %s/%s", i18n.T("Average"), unit.Average, i18n.T("Credits"), formatNum(unit.CreditsEarned), formatNum(unit.Credits))
			doc.SetFont("Helvetica", "", 8)
			doc.SetTextColor(colorMuted[0], colorMuted[1], colorMuted[2])
			doc.CellFormat(contentWidth-100, 6, r.fit(meta, contentWidth-102), "", 1, "R", false, 0, "")

			r.tableRow([]cell{
				{text: i18n.T("Subject"), width: 100, align: "L"},
				{text: i18n.T("Coef."), width: 20, align: "R"},
				{text: i18n.T("Average"), width: 30, align: "R"},
				{text: i18n.T("Credits earned"), width: 30, align: "R"},
			}, 6, true, true, colorMuted, 8)

			for _, subj := range unit.Subjects {
				r.ensure(8)
				col := colorInk
				if subj.Average < 10 {
					col = colorDanger
				}
				r.tableRow([]cell{
					{text: subj.Subject, width: 100, align: "L"},
					{text: formatNum(subj.Coefficient), width: 20, align: "R"},
					{text: fmt.Sprintf("%.2f", subj.Average), width: 30, align: "R"},
					{text: formatNum(subj.CreditsEarned), width: 30, align: "R"},
				}, 6, false, false, col, 9)
			}
			doc.Ln(2)
		}
		doc.Ln(2)
	}
}

func (r *reporter) drawAnnual(snap models.Snapshot) {
	annual, ok := snap.LatestAnnual()
	if !ok {
		return
	}
	r.section(i18n.T("Annual summary"))
	doc := r.doc
	r.ensure(20)
	y := doc.GetY()
	doc.SetFillColor(240, 253, 250)
	doc.RoundedRect(margin, y, contentWidth, 16, 2, "1234", "F")

	blocks := []struct {
		label string
		value string
		x     float64
		w     float64
	}{
		{i18n.T("Average"), fmt.Sprintf("%.2f/20", annual.Average), margin + 4, 46},
		{i18n.T("Credits"), formatNum(annual.CreditsEarned), margin + 54, 36},
		{i18n.T("Jury decision"), annual.DecisionFr, margin + 94, 82},
	}
	for _, b := range blocks {
		doc.SetFont("Helvetica", "", 8)
		doc.SetTextColor(colorMuted[0], colorMuted[1], colorMuted[2])
		doc.SetXY(b.x, y+2)
		doc.CellFormat(b.w, 4, r.fit(b.label, b.w), "", 0, "L", false, 0, "")
		doc.SetFont("Helvetica", "B", 11)
		doc.SetTextColor(colorInk[0], colorInk[1], colorInk[2])
		doc.SetXY(b.x, y+7)
		doc.CellFormat(b.w, 6, r.fit(b.value, b.w), "", 0, "L", false, 0, "")
	}
	doc.SetXY(margin, y+20)
}

func (r *reporter) drawExams(snap models.Snapshot) {
	r.section(i18n.T("Exam grades"))
	if len(snap.Exams) == 0 {
		r.text(i18n.T("No grades published"), 10, colorMuted)
		return
	}
	r.tableRow([]cell{
		{text: i18n.T("Session"), width: 24, align: "L"},
		{text: i18n.T("Subject"), width: 76, align: "L"},
		{text: i18n.T("Coef."), width: 16, align: "R"},
		{text: i18n.T("Grade"), width: 22, align: "R"},
		{text: i18n.T("Appeal deadline"), width: 42, align: "C"},
	}, 6, true, true, colorMuted, 8)

	for _, grade := range snap.Exams {
		r.ensure(8)
		session := i18n.T("Session 1")
		if grade.IsMakeup() {
			session = i18n.T("Make-up")
		}
		gradeText := i18n.T("Not graded")
		var gradeColor *[3]int
		if grade.Grade != nil {
			gradeText = fmt.Sprintf("%.2f", *grade.Grade)
			if *grade.Grade < 10 {
				gradeColor = colorPtr(colorDanger)
			}
		} else {
			gradeColor = colorPtr(colorMuted)
		}
		deadline := "-"
		if grade.Deadline != "" {
			deadline = displayDate(grade.Deadline)
		}
		r.tableRow([]cell{
			{text: session, width: 24, align: "L"},
			{text: grade.Subject, width: 76, align: "L"},
			{text: formatNum(grade.Coeff), width: 16, align: "R"},
			{text: gradeText, width: 22, align: "R", color: gradeColor},
			{text: deadline, width: 42, align: "C"},
		}, 6, false, false, colorInk, 9)
	}
	r.doc.Ln(2)
}

func (r *reporter) drawContinuous(snap models.Snapshot) {
	if len(snap.Continuous) == 0 {
		return
	}
	r.section(i18n.T("Continuous assessment"))
	r.tableRow([]cell{
		{text: i18n.T("Subject"), width: 120, align: "L"},
		{text: i18n.T("Coef."), width: 25, align: "R"},
		{text: i18n.T("Grade"), width: 35, align: "R"},
	}, 6, true, true, colorMuted, 8)

	for _, cc := range snap.Continuous {
		r.ensure(8)
		gradeText := i18n.T("Not graded")
		var gradeColor *[3]int
		if cc.Grade != nil {
			gradeText = fmt.Sprintf("%.2f", *cc.Grade)
			if *cc.Grade < 10 {
				gradeColor = colorPtr(colorDanger)
			}
		} else {
			gradeColor = colorPtr(colorMuted)
		}
		r.tableRow([]cell{
			{text: cc.Subject, width: 120, align: "L"},
			{text: formatNum(cc.Coeff), width: 25, align: "R"},
			{text: gradeText, width: 35, align: "R", color: gradeColor},
		}, 6, false, false, colorInk, 9)
	}
	r.doc.Ln(2)
}

func formatNum(v float64) string {
	if v == math.Trunc(v) {
		return strconv.FormatFloat(v, 'f', 0, 64)
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// displayDate turns "2006-01-02" into "02/01/2006" for the PDF.
func displayDate(s string) string {
	if t, err := time.Parse("2006-01-02", s); err == nil {
		return t.Format("02/01/2006")
	}
	return s
}
