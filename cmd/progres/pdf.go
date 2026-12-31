package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"golang.org/x/term"

	"github.com/ebesythecoder/progres-cli/internal/api"
	"github.com/ebesythecoder/progres-cli/internal/config"
	"github.com/ebesythecoder/progres-cli/internal/i18n"
	"github.com/ebesythecoder/progres-cli/internal/models"
	"github.com/ebesythecoder/progres-cli/internal/pdf"
)

// runPDF implements `progres pdf`. It logs in if needed, downloads one
// enrollment and writes the report, printing the output path on stdout.
func runPDF(args []string) error {
	fs := flag.NewFlagSet("progres pdf", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	var out, year, lang, logo string
	fs.StringVar(&out, "out", "", "")
	fs.StringVar(&out, "o", "", "")
	fs.StringVar(&year, "year", "", "")
	fs.StringVar(&lang, "lang", "", "")
	fs.StringVar(&logo, "logo", "", "")
	fs.Usage = func() {
		fmt.Fprint(fs.Output(), `Usage: progres pdf [--out FILE] [--year YEAR] [--lang en|fr] [--logo FILE]

Log in (saved session, PROGRES_MATRICULE/PROGRES_PASSWORD, or a prompt) and
write your transcript and grades to a PDF file. Without --out, the file is
named after the enrollment, for example releve_2025-2026_L3.pdf.
--logo adds an optional PNG/JPEG/GIF logo (for example your university's)
to the report header.
`)
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unknown argument: %s", fs.Arg(0))
	}
	if err := applyLanguage(lang, false); err != nil {
		return err
	}

	client := api.NewClient()
	tok, err := ensureLogin(client)
	if err != nil {
		return err
	}

	dias, err := client.GetDias(tok.UUID)
	if err != nil {
		return err
	}
	if len(dias) == 0 {
		return errors.New(i18n.T("no enrollment found"))
	}
	dia := dias[0]
	if year != "" {
		found := false
		for _, d := range dias {
			if d.AnneeAcademiqueCode == year {
				dia = d
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("%s: %s", i18n.T("academic year not found"), year)
		}
	}

	student, err := client.GetIndividu(tok.UUID)
	if err != nil {
		return err
	}
	snap := models.Snapshot{Student: student, Enrollment: dia}
	if snap.Exams, err = client.GetExamGrades(dia.ID); err != nil {
		return err
	}
	if snap.Continuous, err = client.GetContinuousGrades(dia.ID); err != nil {
		return err
	}
	if snap.Transcript, err = client.GetTranscript(tok.UUID, dia.ID); err != nil {
		return err
	}
	if snap.Annual, err = client.GetAnnualBilan(tok.UUID, dia.ID); err != nil {
		return err
	}
	if snap.Groups, err = client.GetGroups(dia.ID); err != nil {
		return err
	}

	if out == "" {
		out = pdf.Filename(dia)
	}
	if err := pdf.WriteFileWithOptions(out, snap, time.Now(), pdf.Options{Logo: logo}); err != nil {
		return err
	}
	fmt.Println(out)
	return nil
}

// ensureLogin returns a valid token from the saved session, or logs in using
// PROGRES_MATRICULE and PROGRES_PASSWORD, or prompts on the terminal.
func ensureLogin(client *api.Client) (api.Token, error) {
	if sess, err := config.LoadSession(); err == nil && sess.Token != "" {
		if tok, err := api.ParseToken(sess.Token); err == nil && tok.Valid(time.Now()) {
			client.SetToken(sess.Token)
			return tok, nil
		}
	}

	matricule := os.Getenv("PROGRES_MATRICULE")
	password := os.Getenv("PROGRES_PASSWORD")
	if matricule == "" || password == "" {
		if !term.IsTerminal(int(os.Stdin.Fd())) {
			return api.Token{}, errors.New(i18n.T("Not logged in. Run `progres` to log in, or set PROGRES_MATRICULE and PROGRES_PASSWORD."))
		}
		var err error
		matricule, password, err = promptCredentials(os.Stdin, os.Stderr)
		if err != nil {
			return api.Token{}, err
		}
	}

	raw, err := client.Login(matricule, password)
	if err != nil {
		return api.Token{}, err
	}
	tok, err := api.ParseToken(raw)
	if err != nil {
		return api.Token{}, err
	}
	client.SetToken(raw)
	_ = config.SaveSession(config.Session{Token: raw})
	return tok, nil
}

func promptCredentials(in *os.File, out io.Writer) (string, string, error) {
	reader := bufio.NewReader(in)
	fmt.Fprintf(out, "%s: ", i18n.T("Student ID (matricule)"))
	line, err := reader.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", "", err
	}
	matricule := strings.TrimSpace(line)

	fmt.Fprintf(out, "%s: ", i18n.T("Password"))
	var password string
	if term.IsTerminal(int(in.Fd())) {
		b, err := term.ReadPassword(int(in.Fd()))
		fmt.Fprintln(out)
		if err != nil {
			return "", "", err
		}
		password = string(b)
	} else {
		line, err := reader.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return "", "", err
		}
		password = strings.TrimSpace(line)
	}
	if matricule == "" || password == "" {
		return "", "", errors.New(i18n.T("Enter your student ID and password"))
	}
	return matricule, password, nil
}
