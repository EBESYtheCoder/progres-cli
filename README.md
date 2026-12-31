<h1 align="center">progres-cli</h1>

<p align="center">
  <a href="https://github.com/EBESYtheCoder/progres-cli/actions/workflows/ci.yml"><img src="https://github.com/EBESYtheCoder/progres-cli/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/EBESYtheCoder/progres-cli/releases/latest"><img src="https://img.shields.io/github/v/release/EBESYtheCoder/progres-cli" alt="Latest release"></a>
  <a href="go.mod"><img src="https://img.shields.io/github/go-mod/go-version/EBESYtheCoder/progres-cli" alt="Go version"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue.svg" alt="License: MIT"></a>
</p>

<p align="center">Check your <b>PROGRES (WebEtu)</b> results from the terminal and export them as a PDF, without opening the mobile app.</p>

## Features

- **Exam grades**: regular session and make-up (rattrapage), with an estimated weighted average
- **Semester transcripts**: teaching units (UE), subjects, coefficients, credits earned
- **Annual summary**: average, credits and jury decision
- **Continuous assessment**: CC marks with coefficients
- **Appeal deadlines**: dates to contest a grade, sorted, with days remaining
- **Profile**: student details, enrollment, section and group
- **PDF report**: a printable transcript and grade report, from the menu or with `progres pdf`
- Multiple academic years
- English or French interface
- Remembered session: no need to log in every time
- Works on macOS, Linux and Windows, as a single binary

## Installation

### With Go

Requires [Go](https://go.dev/dl/) 1.27.5 or newer.

```bash
go install github.com/EBESYtheCoder/progres-cli/cmd/progres@latest
```

This installs `progres` in `$(go env GOPATH)/bin`. Make sure that folder is in your `PATH`.

### From source

```bash
git clone https://github.com/EBESYtheCoder/progres-cli.git
cd progres-cli
make install
```

This installs the binary as `progres` in `$(go env GOPATH)/bin`. Make sure that folder is in your `PATH`.

Prebuilt binaries for macOS, Linux and Windows are also attached to each
[release](https://github.com/EBESYtheCoder/progres-cli/releases/latest) (`progres_<os>_<arch>`).

## Usage

```bash
progres
```

Log in with your **student ID** (matricule) and your **PROGRES password**, pick an
academic year, then use the menu.

```bash
progres --lang fr          # French interface (saved for next time)
progres --version          # print the version
progres --help             # show help
```

### Export a PDF

Inside the app, choose **Export PDF**: the file is written in the current folder
(for example `releve_2025-2026_L3.pdf`).

Without opening the interface:

```bash
progres pdf                        # current year, using the saved session
progres pdf --year 2024/2025       # another enrollment
progres pdf --out notes.pdf        # choose the file name
progres pdf --logo usthb.png       # add a university logo to the header
```

`progres pdf` reuses the saved session. If there is none, it uses
`PROGRES_MATRICULE` and `PROGRES_PASSWORD` when set, and otherwise prompts for
them. The PDF contains your details, semester transcripts, annual summary,
exam grades and continuous assessment. It is laid out to fit on a single A4
page; only unusually large result sets continue onto a second page. PROGRES
does not return an institution logo: the USTHB emblem is built in and added
automatically for USTHB students, and `--logo` takes your own PNG, JPEG or GIF
file for any other university (it is placed at the top left of the report).
The USTHB emblem asset is from Wikimedia Commons (CC0).

### Language

The interface is in **English** by default and also available in **French**. To switch:

- pick *Language: Français* in the menu, or press `Ctrl+L` on the login screen;
- or start with `progres --lang fr`, or set `PROGRES_LANG=fr`.

Your choice is saved for next time. Subject names, semesters and jury decisions
come from PROGRES itself, so they stay in French.

## Keyboard shortcuts

| Key                 | Action              |
|---------------------|---------------------|
| `↑` `↓` / `j` `k`   | Navigate, scroll    |
| `Enter`             | Select              |
| `PgUp` / `PgDn`     | Scroll one page     |
| `g` / `G`, `Home` / `End` | Top / bottom  |
| Mouse wheel         | Scroll              |
| `b` / `Esc`         | Back to menu        |
| `q` / `Ctrl+C`      | Quit                |
| `Tab`               | Next field (login)  |
| `Ctrl+L`            | Switch language (login) |

## Privacy

- Your password is **never stored**.
- Only the session token is saved, in `~/.config/progres-cli/session.json` (readable by you only). It expires after about 24 hours.
- **Log out** in the menu deletes that file. Your language choice is kept separately in `settings.json`, in the same folder.
- The app only talks to the official PROGRES servers: `progres.mesrs.dz`, or `api-webetu.mesrs.dz` when the first one does not answer.

## Try it without an account

A fake server with fictional data is included:

```bash
go run ./demo/server
# in another terminal:
PROGRES_API_URL=http://127.0.0.1:8765 go run ./cmd/progres
```

Log in with any non-empty student ID and password (for example `202500000000` / `demo`).

## Development

```bash
make test    # go vet + tests
make build   # build ./progres
```

How the PROGRES API works (hosts, login, endpoints, response fields) is
described in [docs/API.md](docs/API.md).

Releases are built by [GoReleaser](https://goreleaser.com) when a `v*` tag is pushed.

## Disclaimer

This is an **unofficial** project. It is not affiliated with, endorsed by, or
supported by the Algerian Ministry of Higher Education (MESRS) or the PROGRES
platform. It only uses your own account, with your own credentials, to read
your own data.

## Project structure

```
cmd/progres/      the progres command (interface, pdf subcommand, version)
internal/api/     HTTP client for the PROGRES API, token parsing
internal/config/  session and settings files
internal/i18n/    English and French messages
internal/models/  API response types
internal/pdf/     PDF report generation
internal/ui/      terminal interface (Bubble Tea), one file per screen
demo/             fake PROGRES server with fictional data
docs/             API notes
```

## License

[MIT](LICENSE)
