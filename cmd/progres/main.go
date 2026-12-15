package main

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/ebesythecoder/progres-cli/internal/api"
	"github.com/ebesythecoder/progres-cli/internal/config"
	"github.com/ebesythecoder/progres-cli/internal/i18n"
	"github.com/ebesythecoder/progres-cli/internal/ui"
)

const usage = `progres — check your PROGRES (WebEtu) results from the terminal

Usage:
  progres                        start the interactive interface
  progres pdf [--out FILE]       export your results to a PDF
  progres --lang fr              start in French (en or fr; the choice is saved)
  progres --version              print the version
  progres --help                 show this help

The interface language can also be set with PROGRES_LANG=fr, or switched
inside the app (menu, or Ctrl+L on the login screen).

Your password is never stored. The session token is kept in
~/.config/progres-cli/session.json (readable by you only).
`

func main() {
	args := os.Args[1:]
	if len(args) > 0 && args[0] == "pdf" {
		if err := runPDF(args[1:]); err != nil {
			fmt.Fprintf(os.Stderr, "progres: %v\n", err)
			os.Exit(1)
		}
		return
	}

	langFlag := ""
	for len(args) > 0 {
		arg := args[0]
		args = args[1:]
		switch {
		case arg == "-v" || arg == "--version" || arg == "version":
			fmt.Println("progres", buildVersion())
			return
		case arg == "-h" || arg == "--help" || arg == "help":
			fmt.Print(usage)
			return
		case arg == "--lang" || arg == "-l":
			if len(args) == 0 {
				fail("--lang needs a value: en or fr")
			}
			langFlag, args = args[0], args[1:]
		case strings.HasPrefix(arg, "--lang="):
			langFlag = strings.TrimPrefix(arg, "--lang=")
		default:
			fail("unknown argument: " + arg)
		}
	}
	if err := applyLanguage(langFlag, true); err != nil {
		fail(err.Error())
	}

	ui.Version = buildVersion()
	client := api.NewClient()
	model := ui.NewModel(client)
	p := tea.NewProgram(
		model,
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "fatal error: %v\n", err)
		os.Exit(1)
	}
}

// applyLanguage picks the interface language: the --lang flag (saved for next
// time when save is true), then PROGRES_LANG, then the saved choice, then
// English.
func applyLanguage(flag string, save bool) error {
	if flag != "" {
		lang, ok := i18n.Parse(flag)
		if !ok {
			return fmt.Errorf("unknown language: %s (use en or fr)", flag)
		}
		i18n.Set(lang)
		if save {
			settings := config.LoadSettings()
			settings.Lang = string(lang)
			_ = config.SaveSettings(settings)
		}
		return nil
	}
	settings := config.LoadSettings()
	for _, s := range []string{os.Getenv("PROGRES_LANG"), settings.Lang} {
		if lang, ok := i18n.Parse(s); ok {
			i18n.Set(lang)
			return nil
		}
	}
	return nil
}

func fail(msg string) {
	fmt.Fprintf(os.Stderr, "%s\n\n%s", msg, usage)
	os.Exit(2)
}
