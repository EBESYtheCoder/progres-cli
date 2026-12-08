package i18n

// fr maps each English message to its French translation.
var fr = map[string]string{
	// API and errors
	"session expired, please log in again": "Session expirée, veuillez vous reconnecter",
	"wrong student ID or password":         "Matricule ou mot de passe incorrect",
	"server error":                         "Erreur du serveur",
	"invalid response":                     "Réponse invalide",
	"empty token received":                 "Jeton vide reçu",
	"resource not found":                   "Ressource introuvable",
	"cannot reach the PROGRES server, it may be down or busy. Try again in a few minutes.": "Impossible de joindre le serveur PROGRES, il est peut-être indisponible ou surchargé. Réessayez dans quelques minutes.",
	"no enrollment found":     "Aucune inscription trouvée",
	"academic year not found": "Année universitaire introuvable",
	"Not logged in. Run `progres` to log in, or set PROGRES_MATRICULE and PROGRES_PASSWORD.": "Non connecté. Lancez `progres` pour vous connecter, ou définissez PROGRES_MATRICULE et PROGRES_PASSWORD.",

	// Login
	"PROGRES results in your terminal":   "Vos résultats PROGRES dans le terminal",
	"Student ID (matricule)":             "Matricule",
	"Password":                           "Mot de passe",
	"Log in":                             "Se connecter",
	"Enter your student ID and password": "Saisissez votre matricule et votre mot de passe",
	"Logging in…":                        "Connexion…",
	"Loading…":                           "Chargement…",
	"next field":                         "champ suivant",
	"switch language":                    "changer de langue",
	"quit":                               "quitter",

	// Navigation
	"select":   "choisir",
	"open":     "ouvrir",
	"back":     "retour",
	"scroll":   "défiler",
	"top":      "début",
	"bottom":   "fin",
	"Language": "Langue",

	// Errors
	"Something went wrong":                 "Une erreur est survenue",
	"Press Enter to retry, Esc to go back": "Entrée pour réessayer, Échap pour revenir",

	// Year selection
	"Choose an academic year": "Choisissez une année universitaire",

	// Menu
	"Grades":                              "Notes",
	"Exam grades":                         "Notes d'examen",
	"Continuous assessment":               "Contrôle continu",
	"Transcript":                          "Relevé de notes",
	"Deadlines":                           "Délais de recours",
	"Profile":                             "Profil",
	"Export PDF":                          "Exporter en PDF",
	"Switch year":                         "Changer d'année",
	"Log out":                             "Se déconnecter",
	"Quit":                                "Quitter",
	"Exam and make-up session grades":     "Notes des sessions normale et rattrapage",
	"Continuous assessment marks":         "Notes de contrôle continu",
	"Semester results, units and credits": "Résultats du semestre, UE et crédits",
	"Appeal deadlines for your grades":    "Dates limites de dépôt de recours",
	"Your information and groups":         "Vos informations et groupes",
	"Save your results to a PDF file":     "Enregistrer vos résultats dans un fichier PDF",
	"Choose another enrollment":           "Choisir une autre inscription",
	"Forget the saved session":            "Oublier la session enregistrée",
	"Leave the app":                       "Quitter l'application",
	"Logged out":                          "Déconnecté",
	"Language saved":                      "Langue enregistrée",

	// Grades
	"Subject":                                "Matière",
	"Grade":                                  "Note",
	"Not graded":                             "Non notée",
	"Make-up":                                "Rattrapage",
	"Estimated average":                      "Moyenne estimée",
	"graded":                                 "notées",
	"No exam grades published yet":           "Aucune note d'examen publiée pour le moment",
	"No continuous assessment published yet": "Aucune note de contrôle continu publiée pour le moment",

	// Deadlines
	"Appeal deadlines":    "Délais de recours",
	"Appeal deadline":     "Recours",
	"Deadline":            "Date limite",
	"Remaining":           "Restant",
	"No appeal deadlines": "Aucun délai de recours",
	"Deadline passed":     "Délai dépassé",
	"Today":               "Aujourd'hui",
	"Tomorrow":            "Demain",
	"day left":            "jour restant",
	"days left":           "jours restants",

	// Transcript
	"Semester":                    "Semestre",
	"Average":                     "Moyenne",
	"Credits":                     "Crédits",
	"Credits earned":              "Crédits acquis",
	"Credits (earned/total)":      "Crédits (acquis/total)",
	"Teaching unit":               "Unité d'enseignement",
	"No transcript published yet": "Aucun relevé publié pour le moment",
	"Annual summary":              "Bilan annuel",
	"Jury decision":               "Décision du jury",
	"No annual summary yet":       "Aucun bilan annuel pour le moment",
	"Semester average":            "Moyenne du semestre",

	// Profile
	"Name":                "Nom",
	"Date of birth":       "Date de naissance",
	"Place of birth":      "Lieu de naissance",
	"Enrollment":          "Inscription",
	"Institution":         "Établissement",
	"Level":               "Niveau",
	"Program":             "Filière",
	"Specialty":           "Spécialité",
	"Registration number": "Numéro d'inscription",
	"Academic year":       "Année universitaire",
	"Group":               "Groupe",
	"Groups":              "Groupes",
	"No groups found":     "Aucun groupe trouvé",
	"Student":             "Étudiant(e)",

	// Export
	"Generating PDF…":          "Génération du PDF…",
	"Saved to":                 "Enregistré dans",
	"No results to export yet": "Aucun résultat à exporter pour le moment",
	"Export failed":            "Échec de l'export",

	// PDF report
	"Grade Transcript":        "Relevé de notes",
	"Generated on":            "Généré le",
	"No grades published":     "Aucune note publiée",
	"No transcript published": "Aucun relevé publié",
}
