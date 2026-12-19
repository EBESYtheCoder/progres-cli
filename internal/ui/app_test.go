package ui

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/ebesythecoder/progres-cli/internal/api"
	"github.com/ebesythecoder/progres-cli/internal/config"
	"github.com/ebesythecoder/progres-cli/internal/i18n"
	"github.com/ebesythecoder/progres-cli/internal/models"
)

func f(v float64) *float64 { return &v }

func setupEnv(t *testing.T) {
	t.Helper()
	t.Setenv("PROGRES_CONFIG_DIR", t.TempDir())
	i18n.Set(i18n.EN)
	t.Cleanup(func() { i18n.Set(i18n.EN) })
}

func press(t *testing.T, m Model, key string) (Model, tea.Cmd) {
	t.Helper()
	var msg tea.KeyMsg
	switch key {
	case "enter":
		msg = tea.KeyMsg{Type: tea.KeyEnter}
	case "tab":
		msg = tea.KeyMsg{Type: tea.KeyTab}
	case "backspace":
		msg = tea.KeyMsg{Type: tea.KeyBackspace}
	case "up":
		msg = tea.KeyMsg{Type: tea.KeyUp}
	case "down":
		msg = tea.KeyMsg{Type: tea.KeyDown}
	case "esc":
		msg = tea.KeyMsg{Type: tea.KeyEsc}
	case "ctrl+l":
		msg = tea.KeyMsg{Type: tea.KeyCtrlL}
	case "ctrl+u":
		msg = tea.KeyMsg{Type: tea.KeyCtrlU}
	default:
		msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)}
	}
	next, cmd := m.Update(msg)
	return next.(Model), cmd
}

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
			{Subject: "Algorithmique et complexité", Grade: f(14.5), Coeff: 4, Session: "session_1"},
			{Subject: "Réseaux informatiques", Grade: f(8.5), Coeff: 3, Session: "session_1", Deadline: "2026-02-05"},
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
				},
			},
		},
		Annual: []models.AnnuelBilan{
			{Average: 12.2, CreditsEarned: 60, DecisionFr: "Admis(e)"},
		},
		Groups: []models.Group{
			{Section: "Section A", Group: "Groupe 2", Period: "Semestre 5"},
		},
	}
}

func sampleToken() string {
	enc := base64.RawURLEncoding.EncodeToString
	header := enc([]byte(`{"alg":"none","typ":"JWT"}`))
	payload := enc([]byte(`{"uuid":"u-1","exp":4102444800}`))
	return header + "." + payload + ".sig"
}

func replyJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

// fakeAPI serves the same endpoints as the real PROGRES API with the sample
// data for the 201 enrollment; the 202 enrollment has nothing published.
func fakeAPI(t *testing.T) *httptest.Server {
	t.Helper()
	snap := sampleSnapshot()
	dias := []models.Dia{
		snap.Enrollment,
		{ID: 202, AnneeAcademiqueCode: "2024/2025", CodeNiveau: "L2", NiveauLibelleLongLt: "Licence 2 Informatique"},
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/authentication/v1/", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Username == "" || body.Password != "secret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		replyJSON(w, map[string]string{"token": sampleToken()})
	})
	mux.HandleFunc("GET /api/infos/bac/{uuid}/individu", func(w http.ResponseWriter, r *http.Request) {
		replyJSON(w, snap.Student)
	})
	mux.HandleFunc("GET /api/infos/bac/{uuid}/dias", func(w http.ResponseWriter, r *http.Request) {
		replyJSON(w, dias)
	})
	mux.HandleFunc("GET /api/infos/planningSession/dia/{dia}/noteExamens", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("dia") != "201" {
			replyJSON(w, []models.NoteExamen{})
			return
		}
		replyJSON(w, snap.Exams)
	})
	mux.HandleFunc("GET /api/infos/controleContinue/dia/{dia}/notesCC", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("dia") != "201" {
			replyJSON(w, []models.NoteCC{})
			return
		}
		replyJSON(w, snap.Continuous)
	})
	mux.HandleFunc("GET /api/infos/bac/{uuid}/dias/{dia}/periode/bilans", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("dia") != "201" {
			replyJSON(w, []models.PeriodeBilan{})
			return
		}
		replyJSON(w, snap.Transcript)
	})
	mux.HandleFunc("GET /api/infos/bac/{uuid}/dia/{dia}/annuel/bilan", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("dia") != "201" {
			replyJSON(w, []models.AnnuelBilan{})
			return
		}
		replyJSON(w, snap.Annual)
	})
	mux.HandleFunc("GET /api/infos/dia/{dia}/groups", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("dia") != "201" {
			replyJSON(w, []models.Group{})
			return
		}
		replyJSON(w, snap.Groups)
	})
	return httptest.NewServer(mux)
}

func TestLoginInputMaskAndLanguage(t *testing.T) {
	setupEnv(t)
	m := newTestModel(nil, 100, 30, time.Date(2026, 1, 15, 10, 0, 0, 0, time.UTC))
	m.state = stateLogin

	m, _ = press(t, m, "202300000000")
	if got := m.login.fields[0]; got != "202300000000" {
		t.Fatalf("student ID = %q", got)
	}
	m, _ = press(t, m, "enter")
	if m.login.focus != 1 {
		t.Fatalf("focus = %d, want password field", m.login.focus)
	}
	m, _ = press(t, m, "secret")
	if got := m.login.fields[1]; got != "secret" {
		t.Fatalf("password field = %q", got)
	}
	view := m.View()
	if strings.Contains(view, "secret") {
		t.Error("password appears in clear text")
	}
	if !strings.Contains(view, "••••••") {
		t.Errorf("password is not masked in view:\n%s", view)
	}

	m, _ = press(t, m, "tab")
	if m.login.focus != 0 {
		t.Fatalf("focus after tab = %d, want 0", m.login.focus)
	}
	m, _ = press(t, m, "backspace")
	if got := m.login.fields[0]; got != "20230000000" {
		t.Errorf("student ID after backspace = %q", got)
	}

	m, _ = press(t, m, "ctrl+l")
	if i18n.Current() != i18n.FR {
		t.Fatalf("language = %q, want fr", i18n.Current())
	}
	if !strings.Contains(m.View(), "Mot de passe") {
		t.Error("view did not switch to French")
	}

	// Missing password: show an error and do not start a login command.
	m, _ = press(t, m, "tab")
	m, _ = press(t, m, "ctrl+u")
	m, cmd := press(t, m, "enter")
	if cmd != nil {
		t.Error("expected no command when password is empty")
	}
	if m.login.err == nil || m.login.err.Error() != i18n.T("Enter your student ID and password") {
		t.Errorf("login error = %v", m.login.err)
	}
}

func TestLoginAndYearFlow(t *testing.T) {
	setupEnv(t)
	srv := fakeAPI(t)
	defer srv.Close()
	t.Setenv("PROGRES_API_URL", srv.URL)

	m := NewModel(api.NewClient())
	m.state = stateLogin

	m, _ = press(t, m, "202300000000")
	m, _ = press(t, m, "enter")
	m, _ = press(t, m, "secret")
	m, cmd := press(t, m, "enter")
	if m.state != stateLoading || cmd == nil {
		t.Fatalf("after submit: state = %v, cmd = %v", m.state, cmd)
	}

	next, _ := m.Update(cmd())
	m = next.(Model)
	if m.state != stateYear {
		t.Fatalf("after login: state = %v, err = %v", m.state, m.err)
	}
	if len(m.dias) != 2 {
		t.Fatalf("dias = %d, want 2", len(m.dias))
	}
	if _, err := os.Stat(mustSessionPath(t)); err != nil {
		t.Errorf("session was not saved: %v", err)
	}

	// Open the first enrollment.
	m, cmd = press(t, m, "enter")
	if m.state != stateLoading || cmd == nil {
		t.Fatalf("after year select: state = %v, cmd = %v", m.state, cmd)
	}
	next, _ = m.Update(cmd())
	m = next.(Model)
	if m.state != stateMenu {
		t.Fatalf("after year load: state = %v, err = %v", m.state, m.err)
	}
	if m.snap.Enrollment.ID != 201 || len(m.snap.Exams) == 0 || len(m.snap.Transcript) == 0 {
		t.Errorf("snapshot not loaded: %+v", m.snap.Enrollment)
	}
	if view := m.View(); !strings.Contains(view, "Grades") || !strings.Contains(view, "BENALI") {
		t.Errorf("menu view missing content:\n%s", view)
	}

	// Switching back to the year screen and picking the empty year shows
	// empty states instead of failing.
	m.state = stateYear
	m.yearIdx = 1
	m, cmd = press(t, m, "enter")
	next, _ = m.Update(cmd())
	m = next.(Model)
	if m.state != stateMenu || m.snap.Enrollment.ID != 202 {
		t.Fatalf("second year not loaded: state = %v, err = %v", m.state, m.err)
	}
	if len(m.snap.Exams) != 0 {
		t.Errorf("second year should have no grades, got %d", len(m.snap.Exams))
	}
	if !strings.Contains(m.gradesBody(), i18n.T("No exam grades published yet")) {
		t.Error("empty grades message missing")
	}
}

func mustSessionPath(t *testing.T) string {
	t.Helper()
	path, err := config.SessionPath()
	if err != nil {
		t.Fatalf("SessionPath: %v", err)
	}
	return path
}

func TestLoginWrongPassword(t *testing.T) {
	setupEnv(t)
	srv := fakeAPI(t)
	defer srv.Close()
	t.Setenv("PROGRES_API_URL", srv.URL)

	m := NewModel(api.NewClient())
	m.state = stateLogin
	m.login.fields = [2]string{"202300000000", "wrong"}
	m.login.focus = 1

	m, cmd := press(t, m, "enter")
	if cmd == nil {
		t.Fatal("expected login command")
	}
	next, _ := m.Update(cmd())
	m = next.(Model)
	if m.state != stateLogin {
		t.Fatalf("state = %v, want login", m.state)
	}
	if m.login.err == nil || !strings.Contains(m.login.err.Error(), "wrong student ID") {
		t.Errorf("login error = %v", m.login.err)
	}
	if m.login.fields[1] != "" {
		t.Error("password was not cleared after a failed login")
	}
}

func TestMenuAndDataViews(t *testing.T) {
	setupEnv(t)
	now := time.Date(2026, 1, 27, 10, 0, 0, 0, time.UTC)
	m := newTestModel(nil, 110, 34, now)
	m.state = stateMenu
	m.snap = sampleSnapshot()
	m.dias = []models.Dia{m.snap.Enrollment}

	if got := len(m.menuItems()); got != 10 {
		t.Fatalf("menu has %d items, want 10", got)
	}
	view := m.View()
	for _, want := range []string{"Grades", "Export PDF", "BENALI", "2025/2026"} {
		if !strings.Contains(view, want) {
			t.Errorf("menu view missing %q:\n%s", want, view)
		}
	}

	// Navigate down twice to Transcript and open it.
	m, _ = press(t, m, "down")
	m, _ = press(t, m, "down")
	if m.menuIdx != 2 {
		t.Fatalf("menu index = %d, want 2", m.menuIdx)
	}
	m, _ = press(t, m, "enter")
	if m.state != stateTranscript {
		t.Fatalf("state = %v, want transcript", m.state)
	}
	body := m.transcriptBody()
	for _, want := range []string{"Semestre 5", "UE Fondamentale 1", "Algorithmique et complexité", "12.48/20", "Admis(e)"} {
		if !strings.Contains(body, want) {
			t.Errorf("transcript body missing %q:\n%s", want, body)
		}
	}
	if view := m.View(); !strings.Contains(view, "Transcript") || !strings.Contains(view, "2025/2026") {
		t.Error("transcript view missing title/year")
	}

	// Grades screen: weighted averages per session, not-graded row.
	m.state = stateMenu
	m.menuIdx = 0
	m, _ = press(t, m, "enter")
	if m.state != stateGrades {
		t.Fatalf("state = %v, want grades", m.state)
	}
	grades := m.gradesBody()
	for _, want := range []string{"Théorie des graphes", "13.15/20", "Make-up", "11.25/20", "Not graded"} {
		if !strings.Contains(grades, want) {
			t.Errorf("grades body missing %q:\n%s", want, grades)
		}
	}

	// Continuous assessment.
	m.state = stateMenu
	m.menuIdx = 1
	m, _ = press(t, m, "enter")
	if m.state != stateCC {
		t.Fatalf("state = %v, want CC", m.state)
	}
	if body := m.ccBody(); !strings.Contains(body, "Théorie des graphes") || !strings.Contains(body, "15.00") {
		t.Errorf("CC body:\n%s", body)
	}

	// Profile.
	m.state = stateProfile
	profile := m.profileBody()
	for _, want := range []string{"Yacine BENALI", "Licence 3 Informatique", "DEMO-2025", "Section A", "Groupe 2"} {
		if !strings.Contains(profile, want) {
			t.Errorf("profile missing %q:\n%s", want, profile)
		}
	}

	// Empty transcript/CC states.
	m.snap.Transcript = nil
	m.snap.Annual = nil
	if body := m.transcriptBody(); !strings.Contains(body, "No transcript published yet") {
		t.Errorf("empty transcript body = %q", body)
	}
	m.snap.Continuous = nil
	if body := m.ccBody(); !strings.Contains(body, "No continuous assessment published yet") {
		t.Errorf("empty CC body = %q", body)
	}
	m.snap.Groups = nil
	if body := m.profileBody(); !strings.Contains(body, "No groups found") {
		t.Errorf("empty groups body = %q", body)
	}
}

func TestContentScrollAndBack(t *testing.T) {
	setupEnv(t)
	m := newTestModel(nil, 110, 16, time.Date(2026, 1, 27, 10, 0, 0, 0, time.UTC))
	m.state = stateTranscript
	m.snap = sampleSnapshot()

	if max := m.maxScroll(); max <= 0 {
		t.Fatalf("expected scrollable content, maxScroll = %d", max)
	}
	m, _ = press(t, m, "down")
	if m.scroll != 1 {
		t.Errorf("scroll after down = %d, want 1", m.scroll)
	}
	m, _ = press(t, m, "end")
	if m.scroll != m.maxScroll() {
		t.Errorf("scroll after end = %d, want max %d", m.scroll, m.maxScroll())
	}
	m, _ = press(t, m, "pgup")
	if m.scroll >= m.maxScroll() {
		t.Errorf("pgup did not scroll up: %d", m.scroll)
	}
	m, _ = press(t, m, "home")
	if m.scroll != 0 {
		t.Errorf("scroll after home = %d, want 0", m.scroll)
	}

	m, _ = press(t, m, "esc")
	if m.state != stateMenu || m.scroll != 0 {
		t.Errorf("after esc: state = %v, scroll = %d", m.state, m.scroll)
	}
}

func TestDeadlines(t *testing.T) {
	setupEnv(t)
	now := time.Date(2026, 1, 27, 9, 0, 0, 0, time.UTC)
	m := newTestModel(nil, 110, 34, now)
	m.snap = models.Snapshot{Exams: []models.NoteExamen{
		{Subject: "Passé", Grade: f(8), Coeff: 1, Session: "session_1", Deadline: "2026-01-26"},
		{Subject: "Aujourd'hui", Grade: f(9), Coeff: 1, Session: "session_1", Deadline: "2026-01-27"},
		{Subject: "Demain", Grade: f(10), Coeff: 1, Session: "session_1", Deadline: "2026-01-28"},
		{Subject: "Deux jours", Grade: f(11), Coeff: 1, Session: "session_1", Deadline: "2026-01-29"},
		{Subject: "Sans date", Grade: f(12), Coeff: 1, Session: "session_1"},
		{Subject: "Date invalide", Grade: f(12), Coeff: 1, Session: "session_1", Deadline: "not-a-date"},
	}}

	items := m.deadlineItems()
	if len(items) != 4 {
		t.Fatalf("deadline items = %d, want 4", len(items))
	}
	body := m.deadlinesBody()
	for _, want := range []string{"Deadline passed", "Today", "Tomorrow", "2 days left", "26/01/2026"} {
		if !strings.Contains(body, want) {
			t.Errorf("deadlines body missing %q:\n%s", want, body)
		}
	}
	pos := 0
	for _, subject := range []string{"Passé", "Aujourd'hui", "Demain", "Deux jours"} {
		i := strings.Index(body[pos:], subject)
		if i < 0 {
			t.Fatalf("subject %q missing or out of order:\n%s", subject, body)
		}
		pos += i + len(subject)
	}

	m.snap.Exams = nil
	if body := m.deadlinesBody(); !strings.Contains(body, "No appeal deadlines") {
		t.Errorf("empty deadlines body = %q", body)
	}
}

func TestExportPDFAction(t *testing.T) {
	setupEnv(t)
	dir := t.TempDir()
	t.Chdir(dir)

	m := newTestModel(nil, 110, 34, time.Date(2026, 1, 15, 10, 0, 0, 0, time.UTC))
	m.state = stateMenu
	m.snap = sampleSnapshot()
	m.dias = []models.Dia{m.snap.Enrollment}

	exportIdx := -1
	for i, it := range m.menuItems() {
		if it.id == "export" {
			exportIdx = i
		}
	}
	if exportIdx < 0 {
		t.Fatal("export item not found")
	}
	m.menuIdx = exportIdx

	m, _ = press(t, m, "enter")
	if m.state != stateMenu {
		t.Fatalf("state = %v, want menu", m.state)
	}
	if !strings.Contains(m.status, "Saved to") {
		t.Fatalf("status = %q", m.status)
	}
	path := filepath.Join(dir, "releve_2025-2026_L3.pdf")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading exported PDF: %v", err)
	}
	if !strings.HasPrefix(string(data), "%PDF-") {
		t.Error("exported file is not a PDF")
	}
	if !strings.Contains(m.View(), "Saved to") {
		t.Error("menu view does not show the export status")
	}

	// Nothing to export: warn instead of writing a file.
	t.Chdir(t.TempDir())
	m.snap = models.Snapshot{Enrollment: m.snap.Enrollment}
	m, _ = press(t, m, "enter")
	if !strings.Contains(m.status, "No results to export yet") {
		t.Errorf("status = %q, want no-results warning", m.status)
	}
}

func TestMenuLanguageAndLogout(t *testing.T) {
	setupEnv(t)
	m := newTestModel(nil, 110, 34, time.Date(2026, 1, 15, 10, 0, 0, 0, time.UTC))
	m.state = stateMenu
	m.snap = sampleSnapshot()
	m.dias = []models.Dia{m.snap.Enrollment}
	m.client = api.NewClient()

	// Language toggle is the item before Log out.
	items := m.menuItems()
	langIdx, logoutIdx := -1, -1
	for i, it := range items {
		switch it.id {
		case "lang":
			langIdx = i
		case "logout":
			logoutIdx = i
		}
	}
	if langIdx < 0 || logoutIdx < 0 {
		t.Fatal("language or logout item missing")
	}

	m.menuIdx = langIdx
	m, _ = press(t, m, "enter")
	if i18n.Current() != i18n.FR {
		t.Fatalf("language = %q, want fr", i18n.Current())
	}
	if !strings.Contains(m.View(), "Notes") {
		t.Error("menu did not switch to French")
	}

	m.menuIdx = logoutIdx
	m, cmd := press(t, m, "enter")
	if cmd != nil {
		t.Error("logout should not return a command")
	}
	if m.state != stateLogin {
		t.Fatalf("state after logout = %v, want login", m.state)
	}
	if m.token != "" || len(m.dias) != 0 {
		t.Error("logout did not clear the session state")
	}
}

func TestBootWithSavedSession(t *testing.T) {
	setupEnv(t)
	srv := fakeAPI(t)
	defer srv.Close()
	t.Setenv("PROGRES_API_URL", srv.URL)

	if err := config.SaveSession(config.Session{Token: sampleToken()}); err != nil {
		t.Fatalf("SaveSession: %v", err)
	}

	m := NewModel(api.NewClient())
	cmd := m.Init()
	if cmd == nil {
		t.Fatal("Init returned no command")
	}
	next, _ := m.Update(cmd())
	m = next.(Model)
	if m.state != stateYear {
		t.Fatalf("state = %v, want year selection", m.state)
	}
	if m.uuid != "u-1" || len(m.dias) != 2 {
		t.Errorf("session not restored: uuid=%q dias=%d", m.uuid, len(m.dias))
	}
}

func TestBootWithoutSessionGoesToLogin(t *testing.T) {
	setupEnv(t)
	m := NewModel(api.NewClient())
	next, _ := m.Update(m.Init()())
	m = next.(Model)
	if m.state != stateLogin {
		t.Fatalf("state = %v, want login", m.state)
	}
	if !strings.Contains(m.View(), "Student ID") {
		t.Error("login view missing student ID field")
	}
}
