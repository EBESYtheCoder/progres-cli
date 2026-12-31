package pdf

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-pdf/fpdf"

	"github.com/ebesythecoder/progres-cli/internal/i18n"
	"github.com/ebesythecoder/progres-cli/internal/models"
)

func f(v float64) *float64 { return &v }

func sampleSnapshot() models.Snapshot {
	return models.Snapshot{
		Student: models.Individu{
			NomLatin: "BENALI", PrenomLatin: "Yacine",
			DateNaissance: "2004-03-14", LieuNaissance: "Alger",
		},
		Enrollment: models.Dia{
			ID: 201, AnneeAcademiqueCode: "2025/2026", CodeNiveau: "L3",
			NiveauLibelleLongLt:  "Licence 3 Informatique",
			OfLlFiliere:          "Informatique",
			OfLlSpecialite:       "Informatique",
			LlEtablissementLatin: "Université des Sciences et de la Technologie Houari Boumediene",
			NumeroInscription:    "DEMO-2025",
			RefLibelleCycle:      "Licence",
		},
		Exams: []models.NoteExamen{
			{Subject: "Théorie des graphes", Grade: f(16), Coeff: 3, Session: "session_1", Deadline: "2026-01-29"},
			{Subject: "Réseaux informatiques", Grade: f(8.5), Coeff: 3, Session: "session_1"},
			{Subject: "Projet intégrateur", Grade: nil, Coeff: 2, Session: "session_1"},
			{Subject: "Réseaux informatiques", Grade: f(11.25), Coeff: 3, Session: "rattrappage", Deadline: "2026-02-20"},
		},
		Continuous: []models.NoteCC{
			{Subject: "Théorie des graphes", Grade: f(15), Coeff: 3},
			{Subject: "Réseaux informatiques", Grade: f(11), Coeff: 3},
		},
		Transcript: []models.PeriodeBilan{
			{
				ID: 1, Label: "Semestre 5", Average: 12.48, CreditsEarned: 30,
				Units: []models.UnitBilan{
					{
						Label: "UE Fondamentale 1", Nature: "Fondamentale",
						Average: 13.37, Credits: 12, CreditsEarned: 12,
						Subjects: []models.SubjectBilan{
							{Subject: "Algorithmique et complexité", Average: 14.5, Coefficient: 4, CreditsEarned: 6},
							{Subject: "Programmation orientée objet", Average: 12.25, Coefficient: 4, CreditsEarned: 6},
						},
					},
					{
						Label: "UE Fondamentale 2", Nature: "Fondamentale",
						Average: 9.5, Credits: 10, CreditsEarned: 5,
						Subjects: []models.SubjectBilan{
							{Subject: "Bases de données", Average: 9.5, Coefficient: 3, CreditsEarned: 5},
						},
					},
				},
			},
		},
		Annual: []models.AnnuelBilan{
			{Average: 12.2, CreditsEarned: 60, DecisionFr: "Admis(e)", DecisionAr: "ناجح(ة)"},
		},
		Groups: []models.Group{
			{Section: "Section A", Group: "Groupe 2", Period: "Semestre 5"},
		},
	}
}

func assertPDF(t *testing.T, path string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading PDF: %v", err)
	}
	if !bytes.HasPrefix(data, []byte("%PDF-")) {
		t.Errorf("PDF does not start with %%PDF-: %q", data[:min(8, len(data))])
	}
	if !bytes.Contains(data, []byte("%%EOF")) {
		t.Error("PDF has no EOF marker")
	}
	if len(data) < 1000 {
		t.Errorf("PDF is suspiciously small: %d bytes", len(data))
	}
}

func TestWriteFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "report.pdf")
	if err := WriteFile(path, sampleSnapshot(), time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC)); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	assertPDF(t, path)
}

func TestWriteFileEmptyAndFrench(t *testing.T) {
	t.Cleanup(func() { i18n.Set(i18n.EN) })
	i18n.Set(i18n.FR)

	emptyDoc := buildReport(models.Snapshot{}, time.Now())
	if err := emptyDoc.Error(); err != nil {
		t.Fatalf("buildReport empty: %v", err)
	}
	if pages := emptyDoc.PageCount(); pages != 1 {
		t.Errorf("empty report has %d page(s), want 1", pages)
	}

	path := filepath.Join(t.TempDir(), "empty.pdf")
	if err := WriteFile(path, models.Snapshot{}, time.Now()); err != nil {
		t.Fatalf("WriteFile empty: %v", err)
	}
	assertPDF(t, path)

	path = filepath.Join(t.TempDir(), "fr.pdf")
	if err := WriteFile(path, sampleSnapshot(), time.Now()); err != nil {
		t.Fatalf("WriteFile French: %v", err)
	}
	assertPDF(t, path)
}

func TestLongReportPaginates(t *testing.T) {
	snap := sampleSnapshot()
	snap.Transcript = nil
	snap.Exams = nil
	for p := 0; p < 4; p++ {
		period := models.PeriodeBilan{Label: "Semestre", Average: 12, CreditsEarned: 30}
		for u := 0; u < 3; u++ {
			unit := models.UnitBilan{Label: "UE", Nature: "Fondamentale", Average: 12, Credits: 10, CreditsEarned: 10}
			for s := 0; s < 6; s++ {
				unit.Subjects = append(unit.Subjects, models.SubjectBilan{
					Subject: strings.Repeat("Matière très longue ", 4), Average: 12, Coefficient: 2, CreditsEarned: 3,
				})
			}
			period.Units = append(period.Units, unit)
		}
		snap.Transcript = append(snap.Transcript, period)
	}
	for i := 0; i < 40; i++ {
		snap.Exams = append(snap.Exams, models.NoteExamen{
			Subject: strings.Repeat("Sujet ", 8), Grade: f(12), Coeff: 2, Session: "session_1",
		})
	}
	path := filepath.Join(t.TempDir(), "long.pdf")
	doc := buildReport(snap, time.Now())
	if err := doc.Error(); err != nil {
		t.Fatalf("buildReport long: %v", err)
	}
	if pages := doc.PageCount(); pages < 2 {
		t.Errorf("long report has %d page(s), want at least 2", pages)
	}
	if err := doc.OutputFileAndClose(path); err != nil {
		t.Fatalf("WriteFile long: %v", err)
	}
	assertPDF(t, path)
}

func TestFullYearFitsOnePage(t *testing.T) {
	snap := sampleSnapshot()
	snap.Transcript = nil
	snap.Exams = nil
	snap.Continuous = nil
	for p := 0; p < 2; p++ {
		period := models.PeriodeBilan{Label: "Semestre", Average: 12.1, CreditsEarned: 30}
		for u := 0; u < 4; u++ {
			unit := models.UnitBilan{Label: "UE", Nature: "Fondamentale", Average: 12, Credits: 6, CreditsEarned: 6}
			for s := 0; s < 2; s++ {
				unit.Subjects = append(unit.Subjects, models.SubjectBilan{
					Subject: "Matière", Average: 12, Coefficient: 2, CreditsEarned: 3,
				})
			}
			period.Units = append(period.Units, unit)
		}
		snap.Transcript = append(snap.Transcript, period)
	}
	for i := 0; i < 9; i++ {
		snap.Exams = append(snap.Exams, models.NoteExamen{Subject: "Matière", Grade: f(12), Coeff: 2, Session: "session_1"})
	}
	for i := 0; i < 5; i++ {
		snap.Continuous = append(snap.Continuous, models.NoteCC{Subject: "Matière", Grade: f(12), Coeff: 2})
	}

	doc := buildReport(snap, time.Now())
	if err := doc.Error(); err != nil {
		t.Fatalf("buildReport: %v", err)
	}
	if pages := doc.PageCount(); pages != 1 {
		t.Errorf("full-year report has %d page(s), want 1", pages)
	}
}

func TestLogoInHeader(t *testing.T) {
	logo := filepath.Join(t.TempDir(), "logo.png")
	var buf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 32, 32))
	img.Set(0, 0, color.RGBA{R: 10, G: 60, B: 120, A: 255})
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encoding logo: %v", err)
	}
	if err := os.WriteFile(logo, buf.Bytes(), 0o600); err != nil {
		t.Fatalf("writing logo: %v", err)
	}

	path := filepath.Join(t.TempDir(), "with-logo.pdf")
	doc := buildReportWithOptions(sampleSnapshot(), time.Now(), Options{Logo: logo})
	if err := doc.Error(); err != nil {
		t.Fatalf("buildReportWithOptions: %v", err)
	}
	if pages := doc.PageCount(); pages != 1 {
		t.Errorf("report with logo has %d page(s), want 1", pages)
	}
	if err := doc.OutputFileAndClose(path); err != nil {
		t.Fatalf("writing report: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading report: %v", err)
	}
	if !bytes.Contains(data, []byte("/Subtype /Image")) {
		t.Error("logo image was not embedded in the PDF")
	}

	bad := buildReportWithOptions(sampleSnapshot(), time.Now(), Options{Logo: filepath.Join(t.TempDir(), "missing.png")})
	if bad.Error() == nil {
		t.Error("a missing logo file should surface an error")
	}
}

func TestEmbeddedLogoForKnownInstitution(t *testing.T) {
	for _, name := range []string{
		"Universite des Sciences et de la Technologie Houari Boumediene",
		"université des sciences et de la technologie houari boumediène alger",
	} {
		snap := sampleSnapshot()
		snap.Enrollment.LlEtablissementLatin = name
		doc := buildReport(snap, time.Now())
		if err := doc.Error(); err != nil {
			t.Fatalf("buildReport(%q): %v", name, err)
		}
		if pages := doc.PageCount(); pages != 1 {
			t.Errorf("report for %q has %d page(s), want 1", name, pages)
		}
		path := filepath.Join(t.TempDir(), "embedded-logo.pdf")
		if err := doc.OutputFileAndClose(path); err != nil {
			t.Fatalf("OutputFileAndClose: %v", err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("reading PDF: %v", err)
		}
		if !bytes.Contains(data, []byte("/Subtype /Image")) {
			t.Errorf("report for %q is missing the built-in logo", name)
		}
	}

	snap := sampleSnapshot()
	snap.Enrollment.LlEtablissementLatin = "Université d'Alger"
	doc := buildReport(snap, time.Now())
	path := filepath.Join(t.TempDir(), "no-logo.pdf")
	if err := doc.OutputFileAndClose(path); err != nil {
		t.Fatalf("OutputFileAndClose: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading PDF: %v", err)
	}
	if bytes.Contains(data, []byte("/Subtype /Image")) {
		t.Error("unknown institution should not get a built-in logo")
	}
}

func TestFitKeepsTranslatedEncoding(t *testing.T) {
	doc := fpdf.New("P", "mm", "A4", "")
	doc.SetFont("Helvetica", "", 10)
	r := &reporter{doc: doc, tr: doc.UnicodeTranslatorFromDescriptor("")}

	got := r.fit("Université des Sciences et de la Technologie Houari Boumediene", 60)
	if !strings.HasSuffix(got, "...") {
		t.Fatalf("fit did not truncate: %q", got)
	}
	// got holds cp1252 bytes: the accent stays a single 0xE9 byte instead of
	// being double-encoded to UTF-8 (0xC3 0xA9) by rune slicing.
	if !strings.HasPrefix(got, "Universit\xe9 des") {
		t.Errorf("fit corrupted the translated accent: %q", got)
	}
	if full := r.fit("Université", 100); full != "Universit\xe9" {
		t.Errorf("fit changed a string that fits: %q", full)
	}
}

func TestFilename(t *testing.T) {
	cases := []struct {
		dia  models.Dia
		want string
	}{
		{models.Dia{AnneeAcademiqueCode: "2025/2026", CodeNiveau: "L3"}, "releve_2025-2026_L3.pdf"},
		{models.Dia{AnneeAcademiqueCode: "2024/2025"}, "releve_2024-2025.pdf"},
		{models.Dia{}, "releve.pdf"},
		{models.Dia{AnneeAcademiqueCode: " 2025 / 2026 ", CodeNiveau: "M1 IA"}, "releve_2025-2026_M1-IA.pdf"},
	}
	for _, tc := range cases {
		if got := Filename(tc.dia); got != tc.want {
			t.Errorf("Filename(%+v) = %q, want %q", tc.dia, got, tc.want)
		}
	}
}
