// Package ui implements the terminal interface with Bubble Tea.
package ui

import (
	"errors"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/ebesythecoder/progres-cli/internal/api"
	"github.com/ebesythecoder/progres-cli/internal/config"
	"github.com/ebesythecoder/progres-cli/internal/i18n"
	"github.com/ebesythecoder/progres-cli/internal/models"
)

// Version is shown in the interface. cmd/progres sets it on release builds.
var Version = "dev"

type state int

const (
	stateLogin state = iota
	stateLoading
	stateYear
	stateMenu
	stateGrades
	stateCC
	stateTranscript
	stateDeadlines
	stateProfile
	stateError
)

type errorSource int

const (
	errorBoot errorSource = iota
	errorYear
)

// Model is the Bubble Tea model of the whole application.
type Model struct {
	client *api.Client
	state  state
	width  int
	height int
	now    func() time.Time

	// Session and data.
	token string
	uuid  string
	dias  []models.Dia
	snap  models.Snapshot

	// Navigation.
	menuIdx int
	yearIdx int
	scroll  int
	pending models.Dia
	login   loginState
	loading string
	status  string
	err     error
	errSrc  errorSource
}

// NewModel builds the initial model. The caller sets the language first.
func NewModel(client *api.Client) Model {
	return Model{
		client:  client,
		state:   stateLoading,
		width:   100,
		height:  30,
		now:     time.Now,
		loading: i18n.T("Loading…"),
	}
}

// NewModelForTest builds a model with fixed width, height and clock.
func newTestModel(client *api.Client, width, height int, now time.Time) Model {
	m := NewModel(client)
	m.width = width
	m.height = height
	m.now = func() time.Time { return now }
	return m
}

func (m Model) nowTime() time.Time {
	if m.now != nil {
		return m.now()
	}
	return time.Now()
}

type authMsg struct {
	fromLogin bool
	token     string
	uuid      string
	student   models.Individu
	dias      []models.Dia
	err       error
}

type yearMsg struct {
	snap models.Snapshot
	err  error
}

// Init starts loading the saved session.
func (m Model) Init() tea.Cmd {
	return m.bootCmd()
}

func (m Model) bootCmd() tea.Cmd {
	client := m.client
	return func() tea.Msg {
		sess, err := config.LoadSession()
		if err != nil || sess.Token == "" {
			return authMsg{}
		}
		tok, err := api.ParseToken(sess.Token)
		if err != nil || !tok.Valid(time.Now()) {
			_ = config.ClearSession()
			return authMsg{}
		}
		client.SetToken(sess.Token)
		dias, err := client.GetDias(tok.UUID)
		if err != nil {
			return authMsg{err: err}
		}
		student, err := client.GetIndividu(tok.UUID)
		if err != nil {
			return authMsg{err: err}
		}
		return authMsg{token: sess.Token, uuid: tok.UUID, student: student, dias: dias}
	}
}

func (m Model) loginCmd() tea.Cmd {
	client := m.client
	username := strings.TrimSpace(m.login.fields[0])
	password := m.login.fields[1]
	return func() tea.Msg {
		raw, err := client.Login(username, password)
		if err != nil {
			return authMsg{fromLogin: true, err: err}
		}
		tok, err := api.ParseToken(raw)
		if err != nil {
			return authMsg{fromLogin: true, err: err}
		}
		client.SetToken(raw)
		dias, err := client.GetDias(tok.UUID)
		if err != nil {
			return authMsg{fromLogin: true, err: err}
		}
		student, err := client.GetIndividu(tok.UUID)
		if err != nil {
			return authMsg{fromLogin: true, err: err}
		}
		_ = config.SaveSession(config.Session{Token: raw})
		return authMsg{fromLogin: true, token: raw, uuid: tok.UUID, student: student, dias: dias}
	}
}

func (m Model) loadYearCmd(dia models.Dia) tea.Cmd {
	client := m.client
	uuid := m.uuid
	student := m.snap.Student
	return func() tea.Msg {
		snap := models.Snapshot{Student: student, Enrollment: dia}
		var err error
		if snap.Exams, err = client.GetExamGrades(dia.ID); err != nil {
			return yearMsg{err: err}
		}
		if snap.Continuous, err = client.GetContinuousGrades(dia.ID); err != nil {
			return yearMsg{err: err}
		}
		if snap.Transcript, err = client.GetTranscript(uuid, dia.ID); err != nil {
			return yearMsg{err: err}
		}
		if snap.Annual, err = client.GetAnnualBilan(uuid, dia.ID); err != nil {
			return yearMsg{err: err}
		}
		if snap.Groups, err = client.GetGroups(dia.ID); err != nil {
			return yearMsg{err: err}
		}
		return yearMsg{snap: snap}
	}
}

// Update handles every message from Bubble Tea.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil
	case authMsg:
		return m.onAuth(msg)
	case yearMsg:
		return m.onYear(msg)
	case tea.MouseMsg:
		return m.onMouse(msg)
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		switch m.state {
		case stateLogin:
			return m.updateLogin(msg)
		case stateYear:
			return m.updateYear(msg)
		case stateMenu:
			return m.updateMenu(msg)
		case stateError:
			return m.updateError(msg)
		case stateGrades, stateCC, stateTranscript, stateDeadlines, stateProfile:
			return m.updateContent(msg)
		}
	}
	return m, nil
}

func (m Model) onAuth(msg authMsg) (tea.Model, tea.Cmd) {
	if msg.err != nil {
		if msg.fromLogin {
			m.state = stateLogin
			m.login.err = msg.err
			m.login.fields[1] = ""
			return m, nil
		}
		if errors.Is(msg.err, api.ErrUnauthorized) {
			_ = config.ClearSession()
			m.client.SetToken("")
			m.state = stateLogin
			m.login.err = msg.err
			m.login.fields[1] = ""
			return m, nil
		}
		m.err = msg.err
		m.errSrc = errorBoot
		m.state = stateError
		return m, nil
	}
	if msg.token == "" {
		m.state = stateLogin
		m.login.err = nil
		return m, nil
	}
	m.token = msg.token
	m.uuid = msg.uuid
	m.snap = models.Snapshot{Student: msg.student}
	m.dias = msg.dias
	m.yearIdx = 0
	m.menuIdx = 0
	m.scroll = 0
	m.status = ""
	m.login.err = nil
	m.login.fields[1] = ""
	m.state = stateYear
	return m, nil
}

func (m Model) onYear(msg yearMsg) (tea.Model, tea.Cmd) {
	if msg.err != nil {
		if errors.Is(msg.err, api.ErrUnauthorized) {
			_ = config.ClearSession()
			m.client.SetToken("")
			m.token = ""
			m.uuid = ""
			m.state = stateLogin
			m.login.err = msg.err
			m.login.fields[1] = ""
			return m, nil
		}
		m.err = msg.err
		m.errSrc = errorYear
		m.state = stateError
		return m, nil
	}
	m.snap = msg.snap
	m.state = stateMenu
	m.menuIdx = 0
	m.scroll = 0
	m.status = ""
	return m, nil
}

func (m Model) onMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	switch m.state {
	case stateGrades, stateCC, stateTranscript, stateDeadlines, stateProfile:
		switch msg.Button {
		case tea.MouseButtonWheelUp:
			m.scrollBy(-3)
		case tea.MouseButtonWheelDown:
			m.scrollBy(3)
		}
	case stateMenu:
		switch msg.Button {
		case tea.MouseButtonWheelUp:
			m.moveMenu(-1)
		case tea.MouseButtonWheelDown:
			m.moveMenu(1)
		}
	case stateYear:
		switch msg.Button {
		case tea.MouseButtonWheelUp:
			m.moveYear(-1)
		case tea.MouseButtonWheelDown:
			m.moveYear(1)
		}
	}
	return m, nil
}

func (m Model) updateError(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		m.state = stateLoading
		m.loading = i18n.T("Loading…")
		if m.errSrc == errorYear {
			return m, m.loadYearCmd(m.pending)
		}
		return m, m.bootCmd()
	case "esc":
		if m.errSrc == errorYear {
			m.state = stateMenu
			m.scroll = 0
			return m, nil
		}
		m.state = stateLogin
		return m, nil
	}
	return m, nil
}

func (m Model) updateContent(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q":
		return m, tea.Quit
	case "b", "esc":
		m.state = stateMenu
		m.scroll = 0
	case "up", "k":
		m.scrollBy(-1)
	case "down", "j":
		m.scrollBy(1)
	case "pgup":
		m.scrollBy(-m.visibleHeight())
	case "pgdown":
		m.scrollBy(m.visibleHeight())
	case "home", "g":
		m.scroll = 0
	case "end", "G":
		m.scroll = m.maxScroll()
	}
	return m, nil
}

func (m *Model) scrollBy(delta int) {
	m.scroll += delta
	max := m.maxScroll()
	if m.scroll > max {
		m.scroll = max
	}
	if m.scroll < 0 {
		m.scroll = 0
	}
}

func (m Model) maxScroll() int {
	_, body := m.currentBody()
	lines := strings.Count(body, "\n") + 1
	if n := lines - m.visibleHeight(); n > 0 {
		return n
	}
	return 0
}

func (m Model) currentBody() (title, body string) {
	switch m.state {
	case stateGrades:
		return i18n.T("Exam grades"), m.gradesBody()
	case stateCC:
		return i18n.T("Continuous assessment"), m.ccBody()
	case stateTranscript:
		return i18n.T("Transcript"), m.transcriptBody()
	case stateDeadlines:
		return i18n.T("Deadlines"), m.deadlinesBody()
	case stateProfile:
		return i18n.T("Profile"), m.profileBody()
	}
	return "", ""
}

// View renders the current screen.
func (m Model) View() string {
	switch m.state {
	case stateLoading:
		return m.viewLoading()
	case stateLogin:
		return m.viewLogin()
	case stateYear:
		return m.viewYear()
	case stateMenu:
		return m.viewMenu()
	case stateError:
		return m.viewError()
	case stateGrades, stateCC, stateTranscript, stateDeadlines, stateProfile:
		title, body := m.currentBody()
		return m.viewContent(m.contentTitle(title), body)
	}
	return ""
}

func (m Model) contentTitle(title string) string {
	if year := m.snap.Enrollment.AnneeAcademiqueCode; year != "" {
		return title + "  —  " + year
	}
	return title
}
