package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/term"

	"github.com/ebesythecoder/progres-cli/internal/config"
	"github.com/ebesythecoder/progres-cli/internal/models"
)

func f(v float64) *float64 { return &v }

func testToken() string {
	enc := base64.RawURLEncoding.EncodeToString
	return enc([]byte(`{"alg":"none","typ":"JWT"}`)) + "." +
		enc([]byte(`{"uuid":"u-1","exp":4102444800}`)) + ".sig"
}

func replyJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func fakeServer(t *testing.T) *httptest.Server {
	t.Helper()
	dia := models.Dia{
		ID: 201, AnneeAcademiqueCode: "2025/2026", CodeNiveau: "L3",
		NiveauLibelleLongLt:  "Licence 3 Informatique",
		OfLlFiliere:          "Informatique",
		OfLlSpecialite:       "Informatique",
		LlEtablissementLatin: "USTHB",
		NumeroInscription:    "DEMO-2025",
		RefLibelleCycle:      "Licence",
	}
	oldDia := models.Dia{ID: 202, AnneeAcademiqueCode: "2024/2025", CodeNiveau: "L2", NiveauLibelleLongLt: "Licence 2 Informatique"}
	exams := []models.NoteExamen{
		{Subject: "Réseaux", Grade: f(8.5), Coeff: 3, Session: "session_1", Deadline: "2026-02-05"},
		{Subject: "Algorithmique", Grade: f(14.5), Coeff: 4, Session: "session_1"},
	}
	transcript := []models.PeriodeBilan{{
		ID: 1, Label: "Semestre 5", Average: 12.48, CreditsEarned: 30,
		Units: []models.UnitBilan{{
			Label: "UE 1", Nature: "Fondamentale", Average: 13, Credits: 12, CreditsEarned: 12,
			Subjects: []models.SubjectBilan{{Subject: "Réseaux", Average: 12.5, Coefficient: 3, CreditsEarned: 6}},
		}},
	}}
	annual := []models.AnnuelBilan{{Average: 12.2, CreditsEarned: 60, DecisionFr: "Admis(e)"}}
	groups := []models.Group{{Section: "Section A", Group: "Groupe 2", Period: "Semestre 5"}}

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
		replyJSON(w, map[string]string{"token": testToken()})
	})
	mux.HandleFunc("GET /api/infos/bac/{uuid}/individu", func(w http.ResponseWriter, r *http.Request) {
		replyJSON(w, models.Individu{NomLatin: "BENALI", PrenomLatin: "Yacine"})
	})
	mux.HandleFunc("GET /api/infos/bac/{uuid}/dias", func(w http.ResponseWriter, r *http.Request) {
		replyJSON(w, []models.Dia{dia, oldDia})
	})
	mux.HandleFunc("GET /api/infos/planningSession/dia/{dia}/noteExamens", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("dia") != "201" {
			replyJSON(w, []models.NoteExamen{})
			return
		}
		replyJSON(w, exams)
	})
	mux.HandleFunc("GET /api/infos/controleContinue/dia/{dia}/notesCC", func(w http.ResponseWriter, r *http.Request) {
		replyJSON(w, []models.NoteCC{})
	})
	mux.HandleFunc("GET /api/infos/bac/{uuid}/dias/{dia}/periode/bilans", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("dia") != "201" {
			replyJSON(w, []models.PeriodeBilan{})
			return
		}
		replyJSON(w, transcript)
	})
	mux.HandleFunc("GET /api/infos/bac/{uuid}/dia/{dia}/annuel/bilan", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("dia") != "201" {
			replyJSON(w, []models.AnnuelBilan{})
			return
		}
		replyJSON(w, annual)
	})
	mux.HandleFunc("GET /api/infos/dia/{dia}/groups", func(w http.ResponseWriter, r *http.Request) {
		replyJSON(w, groups)
	})
	return httptest.NewServer(mux)
}

func TestRunPDF(t *testing.T) {
	t.Setenv("PROGRES_CONFIG_DIR", t.TempDir())
	srv := fakeServer(t)
	defer srv.Close()
	t.Setenv("PROGRES_API_URL", srv.URL)
	t.Setenv("PROGRES_MATRICULE", "202300000000")
	t.Setenv("PROGRES_PASSWORD", "secret")

	dir := t.TempDir()
	t.Chdir(dir)

	if err := runPDF([]string{"--lang", "en"}); err != nil {
		t.Fatalf("runPDF: %v", err)
	}
	path := filepath.Join(dir, "releve_2025-2026_L3.pdf")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading output: %v", err)
	}
	if !bytes.HasPrefix(data, []byte("%PDF-")) {
		t.Error("output is not a PDF")
	}
	sessionPath, err := config.SessionPath()
	if err != nil {
		t.Fatalf("SessionPath: %v", err)
	}
	if _, err := os.Stat(sessionPath); err != nil {
		t.Errorf("session was not saved: %v", err)
	}

	if err := runPDF([]string{"--lang", "en", "--year", "2024/2025", "--out", "old.pdf"}); err != nil {
		t.Fatalf("runPDF with year: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "old.pdf")); err != nil {
		t.Errorf("old year PDF not written: %v", err)
	}

	err = runPDF([]string{"--lang", "en", "--year", "1999/2000"})
	if err == nil || !strings.Contains(err.Error(), "academic year not found") {
		t.Errorf("unknown year error = %v", err)
	}
}

func TestRunPDFWrongPassword(t *testing.T) {
	t.Setenv("PROGRES_CONFIG_DIR", t.TempDir())
	srv := fakeServer(t)
	defer srv.Close()
	t.Setenv("PROGRES_API_URL", srv.URL)
	t.Setenv("PROGRES_MATRICULE", "202300000000")
	t.Setenv("PROGRES_PASSWORD", "wrong")

	err := runPDF([]string{"--lang", "en", "--out", filepath.Join(t.TempDir(), "x.pdf")})
	if err == nil || !strings.Contains(err.Error(), "wrong student ID") {
		t.Fatalf("error = %v, want wrong credentials message", err)
	}
}

func TestRunPDFNotLoggedIn(t *testing.T) {
	if term.IsTerminal(int(os.Stdin.Fd())) {
		t.Skip("stdin is a terminal; runPDF would prompt for credentials")
	}
	t.Setenv("PROGRES_CONFIG_DIR", t.TempDir())
	srv := fakeServer(t)
	defer srv.Close()
	t.Setenv("PROGRES_API_URL", srv.URL)
	t.Setenv("PROGRES_MATRICULE", "")
	t.Setenv("PROGRES_PASSWORD", "")

	err := runPDF([]string{"--lang", "en", "--out", filepath.Join(t.TempDir(), "x.pdf")})
	if err == nil || !strings.Contains(err.Error(), "Not logged in") {
		t.Fatalf("error = %v, want not logged in", err)
	}
}
