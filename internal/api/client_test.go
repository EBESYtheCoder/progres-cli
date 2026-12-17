package api

import (
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func testClient(url string) *Client {
	return &Client{http: &http.Client{Timeout: 2 * time.Second}, hosts: []string{url}}
}

func TestLogin(t *testing.T) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/authentication/v1/" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("Content-Type = %q", ct)
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode request: %v", err)
		}
		_, _ = io.WriteString(w, `{"token":"abc.def.ghi"}`)
	}))
	defer srv.Close()

	tok, err := testClient(srv.URL).Login("202300000000", "secret")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if tok != "abc.def.ghi" {
		t.Errorf("token = %q", tok)
	}
	if body.Username != "202300000000" || body.Password != "secret" {
		t.Errorf("credentials sent = %+v", body)
	}
}

func TestLoginErrors(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
		want   string
	}{
		{"unauthorized", http.StatusUnauthorized, "", "wrong student ID"},
		{"server error", http.StatusInternalServerError, "", "server error (500)"},
		{"invalid json", http.StatusOK, "not json", "invalid response"},
		{"empty token", http.StatusOK, `{}`, "empty token"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			}))
			defer srv.Close()
			_, err := testClient(srv.URL).Login("u", "p")
			if err == nil {
				t.Fatal("expected an error")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %q, want it to contain %q", err, tc.want)
			}
		})
	}
}

func TestGetMethods(t *testing.T) {
	mux := http.NewServeMux()
	check := func(w http.ResponseWriter, r *http.Request) bool {
		if got := r.Header.Get("authorization"); got != "tok" {
			t.Errorf("%s: authorization = %q, want tok", r.URL.Path, got)
			w.WriteHeader(http.StatusUnauthorized)
			return false
		}
		if got := r.Header.Get("Accept"); got != "application/json" {
			t.Errorf("%s: Accept = %q", r.URL.Path, got)
		}
		w.Header().Set("Content-Type", "application/json")
		return true
	}
	write := func(w http.ResponseWriter, r *http.Request, body string) {
		if check(w, r) {
			_, _ = io.WriteString(w, body)
		}
	}

	mux.HandleFunc("GET /api/infos/bac/{uuid}/individu", func(w http.ResponseWriter, r *http.Request) {
		write(w, r, `{"id":1,"nomLatin":"BENALI","prenomLatin":"Yacine"}`)
	})
	mux.HandleFunc("GET /api/infos/bac/{uuid}/dias", func(w http.ResponseWriter, r *http.Request) {
		write(w, r, `[{"id":201,"anneeAcademiqueCode":"2025/2026","codeNiveau":"L3"}]`)
	})
	mux.HandleFunc("GET /api/infos/planningSession/dia/{dia}/noteExamens", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("dia") != "201" {
			t.Errorf("dia = %q, want 201", r.PathValue("dia"))
		}
		write(w, r, `[{"mcLibelleFr":"Réseaux","noteExamen":8.5,"rattachementMcCoefficient":3,"planningSessionIntitule":"session_1","dateLimiteDepotRecours":"2026-02-05"},{"mcLibelleFr":"Projet","noteExamen":null,"rattachementMcCoefficient":2}]`)
	})
	mux.HandleFunc("GET /api/infos/controleContinue/dia/{dia}/notesCC", func(w http.ResponseWriter, r *http.Request) {
		write(w, r, `[{"mcLibelleFr":"Réseaux","noteCC":11,"coefficient":3}]`)
	})
	mux.HandleFunc("GET /api/infos/bac/{uuid}/dias/{dia}/periode/bilans", func(w http.ResponseWriter, r *http.Request) {
		write(w, r, `[{"periodeLibelleFr":"Semestre 5","moyenne":12.48,"creditAcquis":30,"bilanUes":[{"ueLibelleFr":"UE 1","ueNatureLcFr":"Fondamentale","moyenne":13,"credit":12,"creditAcquis":12,"bilanMcs":[{"mcLibelleFr":"Algo","moyenneGenerale":14.5,"coefficient":4,"creditObtenu":6}]}]}]`)
	})
	// Note the singular "dia" in the annual path.
	mux.HandleFunc("GET /api/infos/bac/{uuid}/dia/{dia}/annuel/bilan", func(w http.ResponseWriter, r *http.Request) {
		write(w, r, `[{"moyenne":12.2,"creditAcquis":60,"typeDecisionLibelleFr":"Admis(e)"}]`)
	})
	mux.HandleFunc("GET /api/infos/dia/{dia}/groups", func(w http.ResponseWriter, r *http.Request) {
		write(w, r, `[{"nomSection":"Section A","nomGroupePedagogique":"Groupe 2","periodeLibelleLongLt":"Semestre 5"}]`)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	c := testClient(srv.URL)
	c.SetToken("tok")

	ind, err := c.GetIndividu("uuid")
	if err != nil || ind.FullName() != "Yacine BENALI" {
		t.Fatalf("GetIndividu = %+v, %v", ind, err)
	}
	dias, err := c.GetDias("uuid")
	if err != nil || len(dias) != 1 || dias[0].ID != 201 {
		t.Fatalf("GetDias = %+v, %v", dias, err)
	}
	exams, err := c.GetExamGrades(201)
	if err != nil || len(exams) != 2 {
		t.Fatalf("GetExamGrades = %+v, %v", exams, err)
	}
	if exams[0].Grade == nil || *exams[0].Grade != 8.5 || !exams[0].IsMakeup() && exams[0].Deadline != "2026-02-05" {
		t.Errorf("first exam = %+v", exams[0])
	}
	if exams[1].Grade != nil {
		t.Errorf("second exam grade should be nil, got %v", *exams[1].Grade)
	}
	cc, err := c.GetContinuousGrades(201)
	if err != nil || len(cc) != 1 || cc[0].Grade == nil || *cc[0].Grade != 11 {
		t.Fatalf("GetContinuousGrades = %+v, %v", cc, err)
	}
	transcript, err := c.GetTranscript("uuid", 201)
	if err != nil || len(transcript) != 1 || len(transcript[0].Units) != 1 || len(transcript[0].Units[0].Subjects) != 1 {
		t.Fatalf("GetTranscript = %+v, %v", transcript, err)
	}
	annual, err := c.GetAnnualBilan("uuid", 201)
	if err != nil || len(annual) != 1 || annual[0].DecisionFr != "Admis(e)" {
		t.Fatalf("GetAnnualBilan = %+v, %v", annual, err)
	}
	groups, err := c.GetGroups(201)
	if err != nil || len(groups) != 1 || groups[0].Group != "Groupe 2" {
		t.Fatalf("GetGroups = %+v, %v", groups, err)
	}
}

func TestGetErrors(t *testing.T) {
	t.Run("unauthorized", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
		}))
		defer srv.Close()
		_, err := testClient(srv.URL).GetDias("uuid")
		if !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("err = %v, want ErrUnauthorized", err)
		}
	})
	t.Run("not found", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}))
		defer srv.Close()
		_, err := testClient(srv.URL).GetDias("uuid")
		if err == nil || errors.Is(err, ErrUnauthorized) || !strings.Contains(err.Error(), "not found") {
			t.Fatalf("err = %v, want not-found error", err)
		}
	})
	t.Run("invalid json", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.WriteString(w, "not json")
		}))
		defer srv.Close()
		_, err := testClient(srv.URL).GetDias("uuid")
		if err == nil || !strings.Contains(err.Error(), "invalid response") {
			t.Fatalf("err = %v, want invalid response", err)
		}
	})
}

func closedAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	return addr
}

func TestHostFailover(t *testing.T) {
	oldDelay := retryDelay
	retryDelay = 0
	t.Cleanup(func() { retryDelay = oldDelay })

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `[]`)
	}))
	defer srv.Close()

	c := &Client{
		http:  &http.Client{Timeout: 2 * time.Second},
		hosts: []string{"http://" + closedAddr(t), srv.URL},
	}
	if _, err := c.GetDias("uuid"); err != nil {
		t.Fatalf("GetDias with failover: %v", err)
	}
	if got := c.preferred.Load(); got != 1 {
		t.Errorf("preferred host = %d, want 1", got)
	}
}

func TestUnreachableServer(t *testing.T) {
	oldDelay := retryDelay
	retryDelay = 0
	t.Cleanup(func() { retryDelay = oldDelay })

	c := &Client{
		http:  &http.Client{Timeout: 2 * time.Second},
		hosts: []string{"http://" + closedAddr(t)},
	}
	_, err := c.GetDias("uuid")
	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), "cannot reach the PROGRES server") {
		t.Errorf("error = %q", err)
	}
}

func TestNewClientHosts(t *testing.T) {
	t.Setenv("PROGRES_API_URL", "http://127.0.0.1:8765/")
	c := NewClient()
	if len(c.hosts) != 1 || c.hosts[0] != "http://127.0.0.1:8765" {
		t.Errorf("hosts = %v, want trimmed override", c.hosts)
	}

	t.Setenv("PROGRES_API_URL", "")
	c = NewClient()
	if len(c.hosts) != 2 || c.hosts[0] != "https://progres.mesrs.dz" || c.hosts[1] != "https://api-webetu.mesrs.dz" {
		t.Errorf("default hosts = %v", c.hosts)
	}
}
