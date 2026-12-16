package models

import "testing"

func ptr(v float64) *float64 { return &v }

func TestSessionAverage(t *testing.T) {
	grades := []NoteExamen{
		{Subject: "A", Grade: ptr(16), Coeff: 3, Session: "session_1"},
		{Subject: "B", Grade: ptr(8), Coeff: 2, Session: "session_1"},
		{Subject: "C", Grade: nil, Coeff: 5, Session: "session_1"},
		{Subject: "B", Grade: ptr(12), Coeff: 2, Session: "rattrappage"},
		{Subject: "D", Grade: ptr(14), Coeff: 4, Session: "rattrappage"},
	}

	avg, n := SessionAverage(grades, false)
	if n != 2 {
		t.Fatalf("regular graded = %d, want 2", n)
	}
	if want := (16.0*3 + 8.0*2) / 5; avg != want {
		t.Errorf("regular average = %v, want %v", avg, want)
	}

	avg, n = SessionAverage(grades, true)
	if n != 2 {
		t.Fatalf("make-up graded = %d, want 2", n)
	}
	if want := (12.0*2 + 14.0*4) / 6; avg != want {
		t.Errorf("make-up average = %v, want %v", avg, want)
	}

	if avg, n := SessionAverage(nil, false); avg != 0 || n != 0 {
		t.Errorf("empty = (%v, %d), want (0, 0)", avg, n)
	}
	// A missing coefficient counts as 1 instead of dividing by zero.
	if avg, n := SessionAverage([]NoteExamen{{Grade: ptr(10), Coeff: 0}}, false); avg != 10 || n != 1 {
		t.Errorf("zero coefficient = (%v, %d), want (10, 1)", avg, n)
	}
}

func TestNoteExamenIsMakeup(t *testing.T) {
	cases := []struct {
		session string
		want    bool
	}{
		{"session_1", false},
		{"rattrappage", true},
		{"RATTRAPPAGE", true},
	}
	for _, tc := range cases {
		if got := (NoteExamen{Session: tc.session}).IsMakeup(); got != tc.want {
			t.Errorf("IsMakeup(%q) = %v, want %v", tc.session, got, tc.want)
		}
	}
}

func TestIndividuFullName(t *testing.T) {
	if got := (Individu{PrenomLatin: "Yacine", NomLatin: "BENALI"}).FullName(); got != "Yacine BENALI" {
		t.Errorf("Latin name = %q", got)
	}
	if got := (Individu{PrenomArabe: "ياسين", NomArabe: "بن علي"}).FullName(); got != "ياسين بن علي" {
		t.Errorf("Arabic fallback = %q", got)
	}
	if got := (Individu{}).FullName(); got != "" {
		t.Errorf("empty name = %q", got)
	}
}

func TestSnapshotLatestAnnualAndHasResults(t *testing.T) {
	var snap Snapshot
	if _, ok := snap.LatestAnnual(); ok {
		t.Error("empty snapshot should have no annual summary")
	}
	if snap.HasResults() {
		t.Error("empty snapshot should have no results")
	}

	snap.Annual = []AnnuelBilan{
		{Average: 11, DecisionFr: "Ajourné(e)"},
		{Average: 12.5, DecisionFr: "Admis(e)"},
	}
	annual, ok := snap.LatestAnnual()
	if !ok || annual.Average != 12.5 || annual.DecisionFr != "Admis(e)" {
		t.Errorf("LatestAnnual = %+v, %v; want last entry", annual, ok)
	}
	if !snap.HasResults() {
		t.Error("snapshot with annual summary should have results")
	}

	groupsOnly := Snapshot{Groups: []Group{{Section: "A"}}}
	if groupsOnly.HasResults() {
		t.Error("groups alone should not count as results")
	}
}
