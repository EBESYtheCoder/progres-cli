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
	topMargin    = 20.0
	bottomMargin = 18.0
	rowHeight    = 6.4
)

// The report is monochrome: black text and rules on white, with neutral grays
// for muted labels and hairlines. Everything must stay readable in black and
// white print.
var (
	colorInk   = [3]int{0, 0, 0}
	colorMuted = [3]int{95, 95, 95}
	colorRule  = [3]int{150, 150, 150}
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
	doc       *fpdf.Fpdf
	tr        func(string) string
	pageH     float64
	student   string
	year      string
	sectionNo int

	// repeat and reSize hold the current table header so it can be redrawn
	// after a page break.
	repeat []cell
	reSize float64
}

type cell struct {
	text  string
	width float64
	align string
	bold  bool
	muted bool
}

// WriteFile builds the PDF report for snap and writes it to path.
func WriteFile(path string, snap models.Snapshot, generatedAt time.Time) error {
	return buildReport(snap, generatedAt).OutputFileAndClose(path)
}

func buildReport(snap models.Snapshot, generatedAt time.Time) *fpdf.Fpdf {
	doc := fpdf.New("P", "mm", "A4", "")
	doc.SetMargins(margin, topMargin, margin)
	doc.SetAutoPageBreak(true, bottomMargin)
	doc.AliasNbPages("{nb}")
	tr := doc.UnicodeTranslatorFromDescriptor("")
	doc.SetTitle(i18n.T("Grade Transcript"), true)
	doc.SetCreator("progres-cli", true)
	if name := snap.Student.FullName(); name != "" {
		doc.SetAuthor(name, true)
	}
	if year := snap.Enrollment.AnneeAcademiqueCode; year != "" {
		doc.SetSubject(i18n.T("Grade Transcript")+" - "+year, true)
	}

	doc.SetFooterFunc(func() {
		_, h := doc.GetPageSize()
		doc.SetDrawColor(colorRule[0], colorRule[1], colorRule[2])
		doc.SetLineWidth(0.25)
		doc.Line(margin, h-15, margin+contentWidth, h-15)
		doc.SetFont("Helvetica", "", 8)
		doc.SetTextColor(colorMuted[0], colorMuted[1], colorMuted[2])
		doc.SetXY(margin, h-13.2)
		doc.CellFormat(contentWidth*0.6, 4, tr(i18n.T("Grade Transcript")), "", 0, "L", false, 0, "")
		page := fmt.Sprintf("%s %d / {nb}", i18n.T("Page"), doc.PageNo())
		doc.CellFormat(contentWidth*0.4, 4, tr(page), "", 0, "R", false, 0, "")
	})

	doc.AddPage()
	_, pageH := doc.GetPageSize()
	r := &reporter{
		doc:     doc,
		tr:      tr,
		pageH:   pageH,
		student: snap.Student.FullName(),
		year:    snap.Enrollment.AnneeAcademiqueCode,
	}

	r.drawHeader(snap, generatedAt)
	r.drawTranscript(snap)
	r.drawAnnual(snap)
	r.drawExams(snap)
	r.drawContinuous(snap)

	return doc
}

// hline draws a full-width horizontal rule at y.
func (r *reporter) hline(y, thickness float64, col [3]int) {
	r.doc.SetDrawColor(col[0], col[1], col[2])
	r.doc.SetLineWidth(thickness)
	r.doc.Line(margin, y, margin+contentWidth, y)
}

// pageBreak starts a new page and repeats a small continuation header.
func (r *reporter) pageBreak() {
	r.doc.AddPage()
	doc := r.doc

	left := r.student
	if left == "" {
		left = i18n.T("Grade Transcript")
	}
	doc.SetFont("Helvetica", "", 8)
	doc.SetTextColor(colorMuted[0], colorMuted[1], colorMuted[2])
	doc.SetXY(margin, 10)
	doc.CellFormat(contentWidth*0.65, 4, r.fit(left, contentWidth*0.65-2), "", 0, "L", false, 0, "")
	doc.CellFormat(contentWidth*0.35, 4, r.fit(r.year, contentWidth*0.35-2), "", 0, "R", false, 0, "")
	doc.SetDrawColor(colorRule[0], colorRule[1], colorRule[2])
	doc.SetLineWidth(0.25)
	doc.Line(margin, 15, margin+contentWidth, 15)
	doc.SetXY(margin, topMargin)
}

func (r *reporter) ensure(height float64) {
	if r.doc.GetY()+height > r.pageH-bottomMargin {
		r.pageBreak()
	}
}

// fit translates s for the PDF core fonts and shortens it with "..." when it
// is wider than width.
func (r *reporter) fit(s string, width float64) string {
	text := r.tr(s)
	if r.doc.GetStringWidth(text) <= width {
		return text
	}
	// tr returns one byte per character (cp1252), so truncate bytes, not
	// UTF-8 runes, to avoid turning accented characters into U+FFFD.
	b := []byte(text)
	for len(b) > 0 && r.doc.GetStringWidth(string(b)+"...") > width {
		b = b[:len(b)-1]
	}
	return string(b) + "..."
}

// drawCells draws one row of cells starting at the left margin. The caller is
// responsible for moving the cursor afterwards.
func (r *reporter) drawCells(cells []cell, y, height float64, boldAll bool, size float64, base [3]int) {
	doc := r.doc
	x := margin
	for _, c := range cells {
		col := base
		if c.muted {
			col = colorMuted
		}
		style := ""
		switch {
		case boldAll || c.bold:
			style = "B"
		case c.muted:
			style = "I"
		}
		doc.SetFont("Helvetica", style, size)
		doc.SetTextColor(col[0], col[1], col[2])
		doc.SetXY(x+1, y)
		doc.CellFormat(c.width-2, height, r.fit(c.text, c.width-2), "", 0, c.align, false, 0, "")
		x += c.width
	}
}

// tableStart draws the header of a table: a strong top rule, a bold header
// row and a thin rule below it. The header is repeated after a page break.
func (r *reporter) tableStart(headers []cell, size float64) {
	r.ensure(16)
	y := r.doc.GetY()
	r.hline(y, 0.5, colorInk)
	r.doc.SetXY(margin, y+1.2)
	r.drawCells(headers, y+1.2, 5.6, true, size, colorInk)
	r.hline(y+7.2, 0.3, colorRule)
	r.doc.SetXY(margin, y+7.8)
	r.repeat = headers
	r.reSize = size
}

// tableRow draws one data row, breaking the page and repeating the column
// headers when there is no room left.
func (r *reporter) tableRow(cells []cell, size float64) {
	if r.doc.GetY()+rowHeight > r.pageH-bottomMargin {
		r.pageBreak()
		y := r.doc.GetY()
		r.hline(y, 0.4, colorRule)
		r.doc.SetXY(margin, y+1.2)
		r.drawCells(r.repeat, y+1.2, 5.6, true, r.reSize, colorInk)
		r.hline(y+7.2, 0.3, colorRule)
		r.doc.SetXY(margin, y+7.8)
	}
	y := r.doc.GetY()
	r.drawCells(cells, y, rowHeight, false, size, colorInk)
	r.doc.SetXY(margin, y+rowHeight)
}

// tableEnd closes a table with a strong bottom rule.
func (r *reporter) tableEnd() {
	y := r.doc.GetY() + 0.3
	r.hline(y, 0.5, colorInk)
	r.doc.SetXY(margin, y+2.2)
	r.repeat = nil
}

// section draws a numbered heading with a rule below it.
func (r *reporter) section(title string) {
	r.sectionNo++
	r.ensure(18)
	doc := r.doc
	doc.Ln(2)
	y := doc.GetY()
	doc.SetFont("Helvetica", "B", 11.5)
	doc.SetTextColor(colorInk[0], colorInk[1], colorInk[2])
	doc.SetXY(margin, y)
	doc.CellFormat(contentWidth, 6, r.fit(fmt.Sprintf("%d. %s", r.sectionNo, title), contentWidth), "", 0, "L", false, 0, "")
	y += 6.2
	r.hline(y, 0.4, colorInk)
	doc.SetXY(margin, y+2.4)
}

// note prints a muted italic line for empty sections.
func (r *reporter) note(s string) {
	doc := r.doc
	doc.SetFont("Helvetica", "I", 9.5)
	doc.SetTextColor(colorMuted[0], colorMuted[1], colorMuted[2])
	doc.SetX(margin)
	doc.CellFormat(contentWidth, 6, r.fit(s, contentWidth), "", 1, "L", false, 0, "")
}

func (r *reporter) drawHeader(snap models.Snapshot, generatedAt time.Time) {
	doc := r.doc
	y := doc.GetY()

	doc.SetFont("Helvetica", "B", 10)
	doc.SetTextColor(colorInk[0], colorInk[1], colorInk[2])
	doc.SetXY(margin, y)
	doc.CellFormat(contentWidth, 5, r.fit(snap.Enrollment.LlEtablissementLatin, contentWidth), "", 0, "L", false, 0, "")

	y += 7.5
	doc.SetFont("Helvetica", "B", 20)
	doc.SetTextColor(colorInk[0], colorInk[1], colorInk[2])
	doc.SetXY(margin, y)
	doc.CellFormat(contentWidth*0.6, 10, r.fit(i18n.T("Grade Transcript"), contentWidth*0.6), "", 0, "L", false, 0, "")
	doc.SetFont("Helvetica", "", 8)
	doc.SetTextColor(colorMuted[0], colorMuted[1], colorMuted[2])
	generated := i18n.T("Generated on") + " " + generatedAt.Format("02/01/2006 15:04")
	doc.SetXY(margin+contentWidth*0.6, y+4.5)
	doc.CellFormat(contentWidth*0.4, 4, r.fit(generated, contentWidth*0.4), "", 0, "R", false, 0, "")

	y += 12
	r.hline(y, 0.8, colorInk)
	r.hline(y+1.4, 0.25, colorInk)
	y += 5.5

	rows := [][2]string{
		{i18n.T("Student"), snap.Student.FullName()},
		{i18n.T("Registration number"), snap.Enrollment.NumeroInscription},
		{i18n.T("Date of birth"), displayDate(snap.Student.DateNaissance)},
		{i18n.T("Place of birth"), snap.Student.LieuNaissance},
		{i18n.T("Academic year"), snap.Enrollment.AnneeAcademiqueCode},
		{i18n.T("Level"), snap.Enrollment.NiveauLibelleLongLt},
		{i18n.T("Program"), snap.Enrollment.OfLlFiliere},
		{i18n.T("Specialty"), snap.Enrollment.OfLlSpecialite},
	}
	for _, row := range rows {
		if strings.TrimSpace(row[1]) == "" {
			continue
		}
		doc.SetFont("Helvetica", "", 8.5)
		doc.SetTextColor(colorMuted[0], colorMuted[1], colorMuted[2])
		doc.SetXY(margin, y)
		doc.CellFormat(45, 5.6, r.fit(row[0], 43), "", 0, "L", false, 0, "")
		doc.SetFont("Helvetica", "B", 9)
		doc.SetTextColor(colorInk[0], colorInk[1], colorInk[2])
		doc.CellFormat(contentWidth-45, 5.6, r.fit(row[1], contentWidth-47), "", 0, "L", false, 0, "")
		y += 5.6
	}
	doc.SetXY(margin, y+2)
}

func (r *reporter) drawTranscript(snap models.Snapshot) {
	r.section(i18n.T("Transcript"))
	if len(snap.Transcript) == 0 {
		r.note(i18n.T("No transcript published"))
		return
	}

	doc := r.doc
	for _, period := range snap.Transcript {
		r.ensure(34)
		y := doc.GetY()
		doc.SetFont("Helvetica", "B", 10.5)
		doc.SetTextColor(colorInk[0], colorInk[1], colorInk[2])
		doc.SetXY(margin, y)
		doc.CellFormat(contentWidth*0.55, 6, r.fit(period.Label, contentWidth*0.55-2), "", 0, "L", false, 0, "")
		summary := fmt.Sprintf("%s: %.2f/20   %s: %s", i18n.T("Average"), period.Average, i18n.T("Credits"), formatNum(period.CreditsEarned))
		doc.SetFont("Helvetica", "", 8.5)
		doc.SetTextColor(colorMuted[0], colorMuted[1], colorMuted[2])
		doc.CellFormat(contentWidth*0.45, 6, r.fit(summary, contentWidth*0.45-2), "", 0, "R", false, 0, "")
		r.hline(y+6.8, 0.35, colorInk)
		doc.SetXY(margin, y+8.6)

		if len(period.Units) == 0 {
			r.note(i18n.T("No grades published"))
		}
		for _, unit := range period.Units {
			r.ensure(26)
			y = doc.GetY()
			title := unit.Label
			if unit.Nature != "" {
				title += " (" + unit.Nature + ")"
			}
			doc.SetFont("Helvetica", "B", 9.5)
			doc.SetTextColor(colorInk[0], colorInk[1], colorInk[2])
			doc.SetXY(margin, y)
			doc.CellFormat(contentWidth*0.6, 5.6, r.fit(title, contentWidth*0.6-2), "", 0, "L", false, 0, "")
			meta := fmt.Sprintf("%s %.2f/20   %s %s/%s", i18n.T("Average"), unit.Average, i18n.T("Credits"), formatNum(unit.CreditsEarned), formatNum(unit.Credits))
			doc.SetFont("Helvetica", "", 8)
			doc.SetTextColor(colorMuted[0], colorMuted[1], colorMuted[2])
			doc.CellFormat(contentWidth*0.4, 5.6, r.fit(meta, contentWidth*0.4-2), "", 0, "R", false, 0, "")
			doc.SetXY(margin, y+6.4)

			r.tableStart([]cell{
				{text: i18n.T("Subject"), width: 100, align: "L"},
				{text: i18n.T("Coef."), width: 20, align: "R"},
				{text: i18n.T("Average"), width: 30, align: "R"},
				{text: i18n.T("Credits earned"), width: 30, align: "R"},
			}, 8)
			for _, subj := range unit.Subjects {
				failing := subj.Average < 10
				r.tableRow([]cell{
					{text: subj.Subject, width: 100, align: "L", bold: failing},
					{text: formatNum(subj.Coefficient), width: 20, align: "R", bold: failing},
					{text: fmt.Sprintf("%.2f", subj.Average), width: 30, align: "R", bold: failing},
					{text: formatNum(subj.CreditsEarned), width: 30, align: "R", bold: failing},
				}, 9)
			}
			r.tableEnd()
			doc.Ln(2.4)
		}
		doc.Ln(1)
	}
}

func (r *reporter) drawAnnual(snap models.Snapshot) {
	annual, ok := snap.LatestAnnual()
	if !ok {
		return
	}
	r.section(i18n.T("Annual summary"))
	doc := r.doc
	r.ensure(24)
	y := doc.GetY() + 1
	doc.SetDrawColor(colorInk[0], colorInk[1], colorInk[2])
	doc.SetLineWidth(0.5)
	doc.Rect(margin, y, contentWidth, 18, "D")
	doc.SetDrawColor(colorRule[0], colorRule[1], colorRule[2])
	doc.SetLineWidth(0.25)
	doc.Line(margin+52, y+3, margin+52, y+15)
	doc.Line(margin+92, y+3, margin+92, y+15)

	decision := annual.DecisionFr
	if strings.TrimSpace(decision) == "" {
		decision = "-"
	}
	blocks := []struct {
		label string
		value string
		x     float64
		w     float64
	}{
		{i18n.T("Average"), fmt.Sprintf("%.2f/20", annual.Average), margin + 4, 46},
		{i18n.T("Credits"), formatNum(annual.CreditsEarned), margin + 56, 34},
		{i18n.T("Jury decision"), decision, margin + 96, contentWidth - 100},
	}
	for _, b := range blocks {
		doc.SetFont("Helvetica", "", 8)
		doc.SetTextColor(colorMuted[0], colorMuted[1], colorMuted[2])
		doc.SetXY(b.x, y+2.5)
		doc.CellFormat(b.w, 4, r.fit(b.label, b.w), "", 0, "L", false, 0, "")
		doc.SetFont("Helvetica", "B", 12.5)
		doc.SetTextColor(colorInk[0], colorInk[1], colorInk[2])
		doc.SetXY(b.x, y+8.2)
		doc.CellFormat(b.w, 6.5, r.fit(b.value, b.w), "", 0, "L", false, 0, "")
	}
	doc.SetXY(margin, y+22)
}

func (r *reporter) drawExams(snap models.Snapshot) {
	r.section(i18n.T("Exam grades"))
	if len(snap.Exams) == 0 {
		r.note(i18n.T("No grades published"))
		return
	}

	r.tableStart([]cell{
		{text: i18n.T("Session"), width: 24, align: "L"},
		{text: i18n.T("Subject"), width: 76, align: "L"},
		{text: i18n.T("Coef."), width: 16, align: "R"},
		{text: i18n.T("Grade"), width: 22, align: "R"},
		{text: i18n.T("Appeal deadline"), width: 42, align: "C"},
	}, 8)

	for _, grade := range snap.Exams {
		session := i18n.T("Session 1")
		if grade.IsMakeup() {
			session = i18n.T("Make-up")
		}
		g := cell{text: i18n.T("Not graded"), width: 22, align: "R", muted: true}
		if grade.Grade != nil {
			g.text = fmt.Sprintf("%.2f", *grade.Grade)
			g.muted = false
			g.bold = *grade.Grade < 10
		}
		deadline := "-"
		if grade.Deadline != "" {
			deadline = displayDate(grade.Deadline)
		}
		r.tableRow([]cell{
			{text: session, width: 24, align: "L"},
			{text: grade.Subject, width: 76, align: "L"},
			{text: formatNum(grade.Coeff), width: 16, align: "R"},
			g,
			{text: deadline, width: 42, align: "C"},
		}, 9)
	}
	r.tableEnd()
}

func (r *reporter) drawContinuous(snap models.Snapshot) {
	if len(snap.Continuous) == 0 {
		return
	}
	r.section(i18n.T("Continuous assessment"))

	r.tableStart([]cell{
		{text: i18n.T("Subject"), width: 120, align: "L"},
		{text: i18n.T("Coef."), width: 25, align: "R"},
		{text: i18n.T("Grade"), width: 35, align: "R"},
	}, 8)

	for _, cc := range snap.Continuous {
		g := cell{text: i18n.T("Not graded"), width: 35, align: "R", muted: true}
		if cc.Grade != nil {
			g.text = fmt.Sprintf("%.2f", *cc.Grade)
			g.muted = false
			g.bold = *cc.Grade < 10
		}
		r.tableRow([]cell{
			{text: cc.Subject, width: 120, align: "L"},
			{text: formatNum(cc.Coeff), width: 25, align: "R"},
			g,
		}, 9)
	}
	r.tableEnd()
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
