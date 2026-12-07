// Package models holds the data returned by the PROGRES (WebEtu) API.
package models

import "strings"

// Individu is the student's civil identity.
type Individu struct {
	ID            int    `json:"id"`
	NomLatin      string `json:"nomLatin"`
	PrenomLatin   string `json:"prenomLatin"`
	NomArabe      string `json:"nomArabe"`
	PrenomArabe   string `json:"prenomArabe"`
	DateNaissance string `json:"dateNaissance"`
	LieuNaissance string `json:"lieuNaissance"`
}

// FullName returns the Latin full name, falling back to the Arabic one.
func (i Individu) FullName() string {
	name := strings.TrimSpace(i.PrenomLatin + " " + i.NomLatin)
	if name != "" {
		return name
	}
	return strings.TrimSpace(i.PrenomArabe + " " + i.NomArabe)
}

// Dia is one enrollment: an academic year, a level and a program.
type Dia struct {
	ID                   int    `json:"id"`
	AnneeAcademiqueCode  string `json:"anneeAcademiqueCode"`
	CodeNiveau           string `json:"codeNiveau"`
	NiveauLibelleLongLt  string `json:"niveauLibelleLongLt"`
	OfLlFiliere          string `json:"ofLlFiliere"`
	OfLlSpecialite       string `json:"ofLlSpecialite"`
	LlEtablissementLatin string `json:"llEtablissementLatin"`
	NumeroInscription    string `json:"numeroInscription"`
	RefLibelleCycle      string `json:"refLibelleCycle"`
	IndividuNomLatin     string `json:"individuNomLatin"`
	IndividuPrenomLatin  string `json:"individuPrenomLatin"`
}

// NoteExamen is one exam grade. Grade is nil until the teacher enters it.
type NoteExamen struct {
	Subject  string   `json:"mcLibelleFr"`
	Grade    *float64 `json:"noteExamen"`
	Coeff    float64  `json:"rattachementMcCoefficient"`
	Session  string   `json:"planningSessionIntitule"`
	Deadline string   `json:"dateLimiteDepotRecours"`
}

// IsMakeup reports whether the grade belongs to the make-up session.
func (n NoteExamen) IsMakeup() bool {
	return strings.Contains(strings.ToLower(n.Session), "rattrap")
}

// SessionAverage returns the coefficient-weighted average of the graded
// exams of one session and how many subjects were graded. It returns 0, 0
// when nothing has been graded yet.
func SessionAverage(grades []NoteExamen, makeup bool) (average float64, graded int) {
	var sum, coeff float64
	for _, g := range grades {
		if g.IsMakeup() != makeup || g.Grade == nil {
			continue
		}
		c := g.Coeff
		if c <= 0 {
			c = 1
		}
		sum += *g.Grade * c
		coeff += c
		graded++
	}
	if coeff == 0 {
		return 0, 0
	}
	return sum / coeff, graded
}

// NoteCC is one continuous assessment grade.
type NoteCC struct {
	Subject string   `json:"mcLibelleFr"`
	Grade   *float64 `json:"noteCC"`
	Coeff   float64  `json:"coefficient"`
}

// SubjectBilan is a subject inside a teaching unit of a semester transcript.
type SubjectBilan struct {
	Subject       string  `json:"mcLibelleFr"`
	Average       float64 `json:"moyenneGenerale"`
	Coefficient   float64 `json:"coefficient"`
	CreditsEarned float64 `json:"creditObtenu"`
}

// UnitBilan is a teaching unit (UE) of a semester transcript.
type UnitBilan struct {
	Label         string         `json:"ueLibelleFr"`
	Nature        string         `json:"ueNatureLcFr"`
	Average       float64        `json:"moyenne"`
	Credits       float64        `json:"credit"`
	CreditsEarned float64        `json:"creditAcquis"`
	Subjects      []SubjectBilan `json:"bilanMcs"`
}

// PeriodeBilan is a semester transcript.
type PeriodeBilan struct {
	ID            int         `json:"id"`
	Label         string      `json:"periodeLibelleFr"`
	Average       float64     `json:"moyenne"`
	CreditsEarned float64     `json:"creditAcquis"`
	Units         []UnitBilan `json:"bilanUes"`
}

// AnnuelBilan is an annual summary entry. The endpoint returns an array and
// the last entry is the most recent one.
type AnnuelBilan struct {
	Average       float64 `json:"moyenne"`
	CreditsEarned float64 `json:"creditAcquis"`
	DecisionFr    string  `json:"typeDecisionLibelleFr"`
	DecisionAr    string  `json:"typeDecisionLibelleAr"`
}

// Group is the student's section and group for one semester.
type Group struct {
	Section string `json:"nomSection"`
	Group   string `json:"nomGroupePedagogique"`
	Period  string `json:"periodeLibelleLongLt"`
}

// Snapshot is everything published for one enrollment.
type Snapshot struct {
	Student    Individu
	Enrollment Dia
	Exams      []NoteExamen
	Continuous []NoteCC
	Transcript []PeriodeBilan
	Annual     []AnnuelBilan
	Groups     []Group
}

// LatestAnnual returns the most recent annual summary, if any.
func (s Snapshot) LatestAnnual() (AnnuelBilan, bool) {
	if len(s.Annual) == 0 {
		return AnnuelBilan{}, false
	}
	return s.Annual[len(s.Annual)-1], true
}

// HasResults reports whether anything is worth exporting.
func (s Snapshot) HasResults() bool {
	return len(s.Exams) > 0 || len(s.Continuous) > 0 || len(s.Transcript) > 0 || len(s.Annual) > 0
}
