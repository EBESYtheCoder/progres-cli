// Package api is a small HTTP client for the PROGRES (WebEtu) API.
package api

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"github.com/ebesythecoder/progres-cli/internal/i18n"
	"github.com/ebesythecoder/progres-cli/internal/models"
)

// defaultHosts are the two official addresses of the same PROGRES API.
// When one refuses the connection, the other usually answers.
var defaultHosts = []string{"https://progres.mesrs.dz", "https://api-webetu.mesrs.dz"}

// maxAttempts is how many times a request is tried when the connection fails.
const maxAttempts = 3

// retryDelay is the pause before trying again.
var retryDelay = 300 * time.Millisecond

// ErrUnauthorized means the server rejected the session token.
var ErrUnauthorized error = unauthorizedError{}

type unauthorizedError struct{}

func (unauthorizedError) Error() string { return i18n.T("session expired, please log in again") }

// Client talks to the PROGRES API.
type Client struct {
	http  *http.Client
	token string
	hosts []string
	// preferred is the index in hosts of the last host that answered.
	preferred atomic.Int32
}

// NewClient creates a client with sensible timeouts. PROGRES_API_URL
// overrides the hosts; that is handy for the fake demo server and tests.
func NewClient() *Client {
	// PROGRES randomly rejects TLS handshakes that offer Go's default
	// post-quantum key exchange, so only offer the classic curves.
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.TLSClientConfig = &tls.Config{
		CurvePreferences: []tls.CurveID{tls.X25519, tls.CurveP256, tls.CurveP384},
	}
	hosts := defaultHosts
	if override := strings.TrimRight(os.Getenv("PROGRES_API_URL"), "/"); override != "" {
		hosts = []string{override}
	}
	return &Client{
		http:  &http.Client{Timeout: 20 * time.Second, Transport: transport},
		hosts: hosts,
	}
}

// SetToken sets the session token sent with later requests.
func (c *Client) SetToken(token string) {
	c.token = token
}

// Login authenticates with the student ID and password and returns the raw
// JWT token.
func (c *Client) Login(username, password string) (string, error) {
	body, _ := json.Marshal(map[string]string{
		"username": username,
		"password": password,
	})
	resp, err := c.do(func(host string) (*http.Request, error) {
		req, err := http.NewRequest(http.MethodPost, host+"/api/authentication/v1/", bytes.NewReader(body))
		if err == nil {
			req.Header.Set("Content-Type", "application/json")
		}
		return req, err
	})
	if err != nil {
		return "", unreachable(err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusUnauthorized {
		return "", errors.New(i18n.T("wrong student ID or password"))
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%s (%d)", i18n.T("server error"), resp.StatusCode)
	}

	var result struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("%s: %w", i18n.T("invalid response"), err)
	}
	if result.Token == "" {
		return "", errors.New(i18n.T("empty token received"))
	}
	return result.Token, nil
}

// GetIndividu fetches the student's civil identity.
func (c *Client) GetIndividu(uuid string) (models.Individu, error) {
	data, err := c.get("/api/infos/bac/" + url.PathEscape(uuid) + "/individu")
	if err != nil {
		return models.Individu{}, err
	}
	return decode[models.Individu](data)
}

// GetDias fetches the student's enrollments.
func (c *Client) GetDias(uuid string) ([]models.Dia, error) {
	data, err := c.get("/api/infos/bac/" + url.PathEscape(uuid) + "/dias")
	if err != nil {
		return nil, err
	}
	return decode[[]models.Dia](data)
}

// GetExamGrades fetches the exam grades of an enrollment.
func (c *Client) GetExamGrades(diaID int) ([]models.NoteExamen, error) {
	data, err := c.get(fmt.Sprintf("/api/infos/planningSession/dia/%d/noteExamens", diaID))
	if err != nil {
		return nil, err
	}
	return decode[[]models.NoteExamen](data)
}

// GetContinuousGrades fetches the continuous assessment grades of an enrollment.
func (c *Client) GetContinuousGrades(diaID int) ([]models.NoteCC, error) {
	data, err := c.get(fmt.Sprintf("/api/infos/controleContinue/dia/%d/notesCC", diaID))
	if err != nil {
		return nil, err
	}
	return decode[[]models.NoteCC](data)
}

// GetTranscript fetches the semester transcripts of an enrollment.
func (c *Client) GetTranscript(uuid string, diaID int) ([]models.PeriodeBilan, error) {
	data, err := c.get(fmt.Sprintf("/api/infos/bac/%s/dias/%d/periode/bilans", url.PathEscape(uuid), diaID))
	if err != nil {
		return nil, err
	}
	return decode[[]models.PeriodeBilan](data)
}

// GetAnnualBilan fetches the annual summary entries of an enrollment.
func (c *Client) GetAnnualBilan(uuid string, diaID int) ([]models.AnnuelBilan, error) {
	data, err := c.get(fmt.Sprintf("/api/infos/bac/%s/dia/%d/annuel/bilan", url.PathEscape(uuid), diaID))
	if err != nil {
		return nil, err
	}
	return decode[[]models.AnnuelBilan](data)
}

// GetGroups fetches the section and group of each semester of an enrollment.
func (c *Client) GetGroups(diaID int) ([]models.Group, error) {
	data, err := c.get(fmt.Sprintf("/api/infos/dia/%d/groups", diaID))
	if err != nil {
		return nil, err
	}
	return decode[[]models.Group](data)
}

// ---------------------------------------------------------------------------
// Internal helpers
// ---------------------------------------------------------------------------

// do sends the request built by newReq. When the connection fails (refused
// TLS handshake, timeout...), it tries again, switching to the other host,
// and remembers the host that answered. An HTTP response from the server,
// even an error status, is returned as is: retrying would not change it.
func (c *Client) do(newReq func(host string) (*http.Request, error)) (*http.Response, error) {
	start := int(c.preferred.Load())
	var lastErr error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		if attempt > 0 {
			time.Sleep(retryDelay)
		}
		i := (start + attempt) % len(c.hosts)
		req, err := newReq(c.hosts[i])
		if err != nil {
			return nil, err
		}
		resp, err := c.http.Do(req)
		if err == nil {
			c.preferred.Store(int32(i))
			return resp, nil
		}
		lastErr = err
	}
	return nil, lastErr
}

// unreachable explains a connection failure in plain words.
func unreachable(err error) error {
	var uerr *url.Error
	if errors.As(err, &uerr) {
		err = uerr.Err
	}
	return fmt.Errorf("%s: %w", i18n.T("cannot reach the PROGRES server, it may be down or busy. Try again in a few minutes."), err)
}

func (c *Client) get(path string) ([]byte, error) {
	resp, err := c.do(func(host string) (*http.Request, error) {
		req, err := http.NewRequest(http.MethodGet, host+path, nil)
		if err == nil {
			req.Header.Set("authorization", c.token)
			req.Header.Set("Accept", "application/json")
		}
		return req, err
	})
	if err != nil {
		return nil, unreachable(err)
	}
	defer func() { _ = resp.Body.Close() }()

	switch {
	case resp.StatusCode == http.StatusUnauthorized:
		return nil, ErrUnauthorized
	case resp.StatusCode == http.StatusNotFound:
		return nil, errors.New(i18n.T("resource not found"))
	case resp.StatusCode < 200 || resp.StatusCode >= 300:
		return nil, fmt.Errorf("%s (%d)", i18n.T("server error"), resp.StatusCode)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", i18n.T("invalid response"), err)
	}
	return data, nil
}

func decode[T any](data []byte) (T, error) {
	var v T
	if err := json.Unmarshal(data, &v); err != nil {
		return v, fmt.Errorf("%s: %w", i18n.T("invalid response"), err)
	}
	return v, nil
}
