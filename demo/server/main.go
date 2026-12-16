// Command server is a fake PROGRES API with fictional data. It lets you try
// progres-cli, including the PDF export, without a real student account.
//
//	go run ./demo/server                       # listens on 127.0.0.1:8765
//	PROGRES_API_URL=http://127.0.0.1:8765 go run ./cmd/progres
package main

import (
	"encoding/base64"
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

const uuid = "00000000-0000-4000-8000-000000000001"

func f(v float64) *float64 { return &v }

func token() string {
	enc := base64.RawURLEncoding.EncodeToString
	header := enc([]byte(`{"alg":"HS256","typ":"JWT"}`))
	payload := enc([]byte(`{"uuid":"` + uuid + `","exp":4102444800}`))
	return header + "." + payload + ".demo"
}

var individu = map[string]any{
	"id": 1, "nomLatin": "BENALI", "prenomLatin": "Yacine",
	"nomArabe": "بن علي", "prenomArabe": "ياسين",
	"dateNaissance": "2004-03-14", "lieuNaissance": "Alger",
}

func dia(id int, year, code, level string) map[string]any {
	return map[string]any{
		"id": id, "anneeAcademiqueCode": year, "codeNiveau": code,
		"niveauLibelleLongLt": level, "niveauId": id, "ofLlFiliere": "Informatique",
		"ofLlSpecialite": "Informatique", "ouvertureOffreFormationId": id,
		"llEtablissementLatin": "Université des Sciences et de la Technologie Houari Boumediene",
		"numeroInscription":    "DEMO-2025",
		"refLibelleCycle":      "Licence",
		"individuNomLatin":     "BENALI",
		"individuPrenomLatin":  "Yacine",
	}
}

var dias = []any{
	dia(201, "2025/2026", "L3", "Licence 3 Informatique"),
	dia(202, "2024/2025", "L2", "Licence 2 Informatique"),
}

func exam(subject string, grade *float64, coef float64, session, deadline string) map[string]any {
	return map[string]any{
		"mcLibelleFr": subject, "noteExamen": grade, "rattachementMcCoefficient": coef,
		"planningSessionIntitule": session, "dateLimiteDepotRecours": deadline,
	}
}

var exams = []any{
	exam("Théorie des graphes", f(16), 3, "session_1", "2026-01-29"),
	exam("Algorithmique et complexité", f(14.5), 4, "session_1", "2026-01-29"),
	exam("Programmation orientée objet", f(12.25), 4, "session_1", ""),
	exam("Bases de données", f(10.75), 3, "session_1", ""),
	exam("Réseaux informatiques", f(8.5), 3, "session_1", "2026-02-05"),
	exam("Génie logiciel", f(13), 2, "session_1", ""),
	exam("Anglais scientifique", f(15.5), 1, "session_1", ""),
	exam("Projet intégrateur", nil, 2, "session_1", ""),
	exam("Réseaux informatiques", f(11.25), 3, "rattrappage", "2026-02-20"),
}

var notesCC = []any{
	map[string]any{"mcLibelleFr": "Théorie des graphes", "noteCC": 15, "coefficient": 3},
	map[string]any{"mcLibelleFr": "Algorithmique et complexité", "noteCC": 13.5, "coefficient": 4},
	map[string]any{"mcLibelleFr": "Programmation orientée objet", "noteCC": 16, "coefficient": 4},
	map[string]any{"mcLibelleFr": "Bases de données", "noteCC": 12, "coefficient": 3},
	map[string]any{"mcLibelleFr": "Réseaux informatiques", "noteCC": 11, "coefficient": 3},
}

func mc(name string, avg, coef, credits float64) map[string]any {
	return map[string]any{
		"mcLibelleFr": name, "moyenneGenerale": avg,
		"coefficient": coef, "creditObtenu": credits,
	}
}

func ue(name, nature string, avg, credits, earned float64, subjects ...any) map[string]any {
	return map[string]any{
		"ueLibelleFr": name, "ueNatureLcFr": nature, "moyenne": avg,
		"credit": credits, "creditAcquis": earned, "bilanMcs": subjects,
	}
}

var bilans = []any{
	map[string]any{
		"id": 1, "periodeLibelleFr": "Semestre 5",
		"niveauLibelleLongLt": "Licence 3 Informatique",
		"moyenne":             12.48, "moyenneSemestre": 12.48, "creditAcquis": 30,
		"bilanUes": []any{
			ue("UE Fondamentale 1", "Fondamentale", 13.37, 12, 12,
				mc("Algorithmique et complexité", 14.5, 4, 6),
				mc("Programmation orientée objet", 12.25, 4, 6)),
			ue("UE Fondamentale 2", "Fondamentale", 10.81, 10, 10,
				mc("Bases de données", 10.75, 3, 5),
				mc("Réseaux informatiques", 10.87, 3, 5)),
			ue("UE Méthodologique", "Méthodologique", 13.67, 6, 6,
				mc("Théorie des graphes", 16, 3, 4),
				mc("Génie logiciel", 13, 2, 2)),
			ue("UE Transversale", "Transversale", 15.5, 2, 2,
				mc("Anglais scientifique", 15.5, 1, 2)),
		},
	},
	map[string]any{
		"id": 2, "periodeLibelleFr": "Semestre 6",
		"niveauLibelleLongLt": "Licence 3 Informatique",
		"moyenne":             11.92, "moyenneSemestre": 11.92, "creditAcquis": 30,
		"bilanUes": []any{
			ue("UE Fondamentale 1", "Fondamentale", 11.25, 12, 12,
				mc("Compilation", 11, 4, 6),
				mc("Intelligence artificielle", 11.5, 4, 6)),
			ue("UE Fondamentale 2", "Fondamentale", 11.67, 10, 10,
				mc("Sécurité informatique", 12, 3, 5),
				mc("Systèmes distribués", 11.33, 3, 5)),
			ue("UE Méthodologique", "Méthodologique", 12.33, 6, 6,
				mc("Projet intégrateur", 12.33, 3, 6),
				mc("Recherche opérationnelle", 12.33, 2, 0)),
			ue("UE Transversale", "Transversale", 14, 2, 2,
				mc("Éthique et déontologie", 14, 1, 2)),
		},
	},
}

var annuel = []any{
	map[string]any{"moyenne": 12.2, "creditAcquis": 60, "typeDecisionLibelleFr": "Admis(e)", "typeDecisionLibelleAr": "ناجح(ة)"},
}

var groups = []any{
	map[string]any{"nomSection": "Section A", "nomGroupePedagogique": "Groupe 2", "periodeLibelleLongLt": "Semestre 5"},
	map[string]any{"nomSection": "Section A", "nomGroupePedagogique": "Groupe 1", "periodeLibelleLongLt": "Semestre 6"},
}

func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("writing response: %v", err)
	}
}

// emptyYear is the older enrollment: nothing is published for it, which is
// what a real account returns for a year without grades yet.
func forYear(diaID string, data any) any {
	if diaID != "201" {
		return []any{}
	}
	return data
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/authentication/v1/", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || strings.TrimSpace(body.Username) == "" || body.Password == "" {
			http.Error(w, `{"error":"invalid credentials"}`, http.StatusUnauthorized)
			return
		}
		reply(w, map[string]string{"token": token()})
	})

	mux.HandleFunc("GET /api/infos/bac/{uuid}/individu", func(w http.ResponseWriter, r *http.Request) {
		reply(w, individu)
	})
	mux.HandleFunc("GET /api/infos/bac/{uuid}/dias", func(w http.ResponseWriter, r *http.Request) {
		reply(w, dias)
	})
	mux.HandleFunc("GET /api/infos/planningSession/dia/{dia}/noteExamens", func(w http.ResponseWriter, r *http.Request) {
		reply(w, forYear(r.PathValue("dia"), exams))
	})
	mux.HandleFunc("GET /api/infos/controleContinue/dia/{dia}/notesCC", func(w http.ResponseWriter, r *http.Request) {
		reply(w, forYear(r.PathValue("dia"), notesCC))
	})
	mux.HandleFunc("GET /api/infos/bac/{uuid}/dias/{dia}/periode/bilans", func(w http.ResponseWriter, r *http.Request) {
		reply(w, forYear(r.PathValue("dia"), bilans))
	})
	mux.HandleFunc("GET /api/infos/bac/{uuid}/dia/{dia}/annuel/bilan", func(w http.ResponseWriter, r *http.Request) {
		reply(w, forYear(r.PathValue("dia"), annuel))
	})
	mux.HandleFunc("GET /api/infos/dia/{dia}/groups", func(w http.ResponseWriter, r *http.Request) {
		reply(w, forYear(r.PathValue("dia"), groups))
	})

	log.Println("fake PROGRES API on http://127.0.0.1:8765 (fictional data)")
	log.Fatal(http.ListenAndServe("127.0.0.1:8765", mux))
}
