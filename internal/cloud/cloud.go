// Package cloud signs in to a Vigil server and keeps the local database in
// step with it.
package cloud

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/shrsv/vigil/internal/domain"
	"github.com/shrsv/vigil/internal/store"
)

// batch matches the server's limit on changes per request.
const batch = 500

const stateKey = "cloud"

// ErrSignedOut means the server no longer accepts this sign-in.
var ErrSignedOut = errors.New("sign in again to keep syncing")

// Secrets protects the session token at rest.
type Secrets interface {
	Seal([]byte) ([]byte, error)
	Open([]byte) ([]byte, error)
}

type state struct {
	Server  string `json:"server"`
	Email   string `json:"email"`
	Picture string `json:"picture"` // a data: address, or ""
	Token   []byte `json:"token"`   // sealed; empty when signed out
	Cursor  string `json:"cursor"`
	// HistoryCursor is the last replaced version received.
	HistoryCursor int64 `json:"historyCursor"`
	LastSync      int64 `json:"lastSync"` // unix seconds
	// Owner is the account this computer's entries were synced to.
	Owner string `json:"owner"`
	// SettingsSent is the stamp of the settings the server already has, or
	// adoptSettings right after signing in.
	SettingsSent int64 `json:"settingsSent"`
}

// adoptSettings makes the account's settings win over this computer's at the
// first sync after signing in.
const adoptSettings = -1

type settingsDoc struct {
	Data      string `json:"data"`
	UpdatedAt int64  `json:"updatedAt"`
}

// Status is what the UI shows.
type Status struct {
	Server    string `json:"server"`
	Email     string `json:"email"`
	Picture   string `json:"picture"` // a data: address, or ""
	SignedIn  bool   `json:"signedIn"`
	SigningIn bool   `json:"signingIn"`
	LastSync  int64  `json:"lastSync"`
	Syncing   bool   `json:"syncing"`
	Waiting   int    `json:"waiting"` // entries not yet sent
	Error     string `json:"error"`
}

type Client struct {
	Store         *store.Store
	Secrets       Secrets
	DefaultServer string
	Device        string
	HTTP          *http.Client

	mu        sync.Mutex // one sync, sign-in or sign-out writes state at a time
	view      sync.Mutex // guards the fields below
	signingIn bool
	syncing   bool
	onChange  func()
	lastError string
	// The sign-in waiting for its link, see SignInByLink.
	linked     chan error
	cancelLink context.CancelFunc
}

func (c *Client) load() (state, error) {
	s := state{Server: c.DefaultServer}
	err := c.Store.Get(stateKey, &s)
	if s.Server == "" {
		s.Server = c.DefaultServer
	}
	return s, err
}

// OnChange sets what to call when a sync starts and ends.
func (c *Client) OnChange(f func()) {
	c.view.Lock()
	defer c.view.Unlock()
	c.onChange = f
}

func (c *Client) setSyncing(on bool) {
	c.view.Lock()
	c.syncing = on
	f := c.onChange
	c.view.Unlock()
	if f != nil {
		f()
	}
}

func (c *Client) setError(err error) {
	c.view.Lock()
	defer c.view.Unlock()
	c.lastError = ""
	if err != nil {
		c.lastError = err.Error()
	}
}

func (c *Client) Status() (Status, error) {
	s, err := c.load()
	waiting := 0
	if err == nil && len(s.Token) > 0 {
		waiting, err = c.Store.Waiting()
	}
	c.view.Lock()
	defer c.view.Unlock()
	return Status{
		Server: s.Server, Email: s.Email, Picture: s.Picture, SignedIn: len(s.Token) > 0, SigningIn: c.signingIn,
		LastSync: s.LastSync, Syncing: c.syncing, Waiting: waiting, Error: c.lastError,
	}, err
}

// CleanServer checks a server address and removes trailing slashes.
func CleanServer(server string) (string, error) {
	server = strings.TrimRight(strings.TrimSpace(server), "/")
	u, err := url.Parse(server)
	local := err == nil && (u.Hostname() == "127.0.0.1" || u.Hostname() == "localhost")
	if err != nil || u.Host == "" || (u.Scheme != "https" && !(local && u.Scheme == "http")) {
		return "", errors.New("enter the server address, starting with https://")
	}
	return server, nil
}

// SignIn opens the browser and waits for the server to send the user back to
// this computer with a one-time code, bound to this attempt by PKCE.
func (c *Client) SignIn(ctx context.Context, server string, openBrowser func(string) error) (err error) {
	server, err = CleanServer(server)
	if err != nil {
		return err
	}
	c.view.Lock()
	if c.signingIn {
		c.view.Unlock()
		return errors.New("sign-in is already open in your browser")
	}
	c.signingIn = true
	c.view.Unlock()
	defer func() {
		c.view.Lock()
		c.signingIn = false
		c.view.Unlock()
		c.setError(err)
	}()

	if err := c.checkServer(ctx, server); err != nil {
		return err
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	stateParam, verifier := random(), random()
	codes := make(chan string, 1)
	srv := &http.Server{ReadHeaderTimeout: 10 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.URL.Path != "/callback" || q.Get("state") != stateParam || q.Get("code") == "" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, `<!doctype html><title>Vigil</title><p style="font:18px system-ui;margin:3rem">You can close this tab and return to Vigil.</p>`)
		select {
		case codes <- q.Get("code"):
		default:
		}
	})}
	go srv.Serve(listener)
	defer func() {
		done, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		srv.Shutdown(done)
	}()

	redirect := "http://" + listener.Addr().String() + "/callback"
	if err := openBrowser(startURL(server, redirect, stateParam, verifier)); err != nil {
		return fmt.Errorf("opening the browser: %w", err)
	}

	var code string
	select {
	case code = <-codes:
	case <-ctx.Done():
		return errors.New("sign-in was not completed in the browser")
	}
	return c.finishSignIn(ctx, server, code, verifier)
}

func (c *Client) checkServer(ctx context.Context, server string) error {
	var health struct {
		SignIn []string `json:"signIn"`
	}
	if err := c.call(ctx, http.MethodGet, server+"/health", "", nil, &health); err != nil {
		return fmt.Errorf("cannot reach the server: %w", err)
	}
	if len(health.SignIn) == 0 {
		return errors.New("sign-in has not been set up on this server yet")
	}
	return nil
}

func startURL(server, redirect, stateParam, verifier string) string {
	challenge := sha256.Sum256([]byte(verifier))
	return server + "/auth/google/start?" + url.Values{
		"redirect":  {redirect},
		"state":     {stateParam},
		"challenge": {base64.RawURLEncoding.EncodeToString(challenge[:])},
	}.Encode()
}

// finishSignIn swaps the one-time code for a session and saves it.
func (c *Client) finishSignIn(ctx context.Context, server, code, verifier string) error {
	var session struct {
		Token   string `json:"token"`
		Email   string `json:"email"`
		Picture string `json:"picture"` // older servers send none
	}
	body := map[string]string{"code": code, "verifier": verifier, "device": c.Device}
	if err := c.call(ctx, http.MethodPost, server+"/auth/token", "", body, &session); err != nil {
		return err
	}
	picture := c.picture(ctx, session.Picture)

	c.mu.Lock()
	defer c.mu.Unlock()
	s, err := c.load()
	if err != nil {
		return err
	}
	if s.Owner != "" && s.Owner != session.Email {
		return fmt.Errorf("the entries on this computer belong to %s; sign in with that account", s.Owner)
	}
	sealed, err := c.Secrets.Seal([]byte(session.Token))
	if err != nil {
		return err
	}
	if err := c.Store.ResendAll(); err != nil {
		return err
	}
	s.Server, s.Email, s.Owner, s.Token, s.Cursor, s.HistoryCursor = server, session.Email, session.Email, sealed, "", 0
	s.Picture = picture
	s.SettingsSent = adoptSettings
	return c.Store.Put(stateKey, s)
}

// SignOut forgets the session. Entries stay on this computer.
func (c *Client) SignOut(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.signOut(ctx)
}

// Erase signs out and deletes every entry on this computer. The server's copy
// is untouched.
func (c *Client) Erase(ctx context.Context) error {
	// Held throughout, so a sync cannot bring entries back halfway.
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.signOut(ctx); err != nil {
		return err
	}
	if err := c.Store.DeleteEntries(); err != nil {
		return err
	}
	s, err := c.load()
	if err != nil {
		return err
	}
	s.Owner = "" // nothing left that belongs to anyone
	return c.Store.Put(stateKey, s)
}

// EraseServer deletes everything this account has on the server. This computer
// keeps its entries and stays signed in; only later edits are sent again.
func (c *Client) EraseServer(ctx context.Context) error {
	// Held throughout, so a sync cannot upload halfway.
	c.mu.Lock()
	defer c.mu.Unlock()
	s, err := c.load()
	if err != nil {
		return err
	}
	token, err := c.Secrets.Open(s.Token)
	if err != nil {
		return err
	}
	if len(token) == 0 {
		return errors.New("sign in to delete the data in the cloud")
	}
	if err := c.call(ctx, http.MethodPost, s.Server+"/v1/erase", string(token), struct{}{}, nil); err != nil {
		return err
	}
	_, stamp, err := c.Store.SettingsDoc()
	if err != nil {
		return err
	}
	s.SettingsSent = stamp // not sent again until changed
	if err := c.Store.Put(stateKey, s); err != nil {
		return err
	}
	return c.Store.ForgetPending()
}

// Member is someone the admin has invited.
type Member struct {
	Email     string `json:"email"`
	InvitedAt int64  `json:"invitedAt"` // unix milliseconds
	LastSeen  int64  `json:"lastSeen"`  // unix milliseconds; 0 when not signed in
	Joined    int    `json:"joined"`    // 1 once they have signed in
}

// Members is the server's invite list. Admin is false for everyone else.
type Members struct {
	Admin   bool     `json:"admin"`
	Members []Member `json:"members"`
}

var errForbidden = errors.New("only the admin can manage who has access")

// Members reads the invite list, after adding or removing email if one is
// given. It reports Admin false when signed out or not the admin.
func (c *Client) Members(ctx context.Context, email string, remove bool) (Members, error) {
	s, err := c.load()
	if err != nil {
		return Members{}, err
	}
	token, err := c.Secrets.Open(s.Token)
	if err != nil || len(token) == 0 {
		return Members{}, err
	}
	method, body := http.MethodGet, any(nil)
	if email != "" {
		method, body = http.MethodPost, map[string]any{"email": email, "remove": remove}
	}
	out := Members{Admin: true}
	err = c.call(ctx, method, s.Server+"/v1/members", string(token), body, &out)
	if errors.Is(err, errForbidden) {
		return Members{}, nil
	}
	return out, err
}

// signOut expects c.mu to be held.
func (c *Client) signOut(ctx context.Context) error {
	s, err := c.load()
	if err != nil {
		return err
	}
	if token, err := c.Secrets.Open(s.Token); err == nil && len(token) > 0 {
		// Best effort: signing out must work offline.
		_ = c.call(ctx, http.MethodPost, s.Server+"/auth/logout", string(token), struct{}{}, nil)
	}
	s.Token, s.Email, s.Picture, s.Cursor, s.HistoryCursor, s.LastSync = nil, "", "", "", 0, 0
	c.setError(nil)
	return c.Store.Put(stateKey, s)
}

// Sync sends local edits and applies remote ones. It does nothing when signed
// out, and reports whether local entries changed.
func (c *Client) Sync(ctx context.Context) (changed bool, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	s, err := c.load()
	if err != nil || len(s.Token) == 0 {
		return false, err
	}
	c.setSyncing(true)
	// The error is noted first, so that it is there when the end is reported.
	defer func() { c.setError(err); c.setSyncing(false) }()
	token, err := c.Secrets.Open(s.Token)
	if err != nil {
		return false, fmt.Errorf("reading the saved sign-in: %w", err)
	}

	for {
		sent, err := c.Store.Dirty(batch)
		if err != nil {
			return changed, err
		}
		var res struct {
			Cursor   string         `json:"cursor"`
			Changes  []domain.Entry `json:"changes"`
			More     bool           `json:"more"`
			Settings *settingsDoc   `json:"settings"`
			// Absent from older servers.
			History       []domain.Version `json:"history"`
			HistoryCursor int64            `json:"historyCursor"`
		}
		body := map[string]any{"cursor": s.Cursor, "historyAfter": s.HistoryCursor, "changes": append([]domain.Entry{}, sent...)}
		data, stamp, err := c.Store.SettingsDoc()
		if err != nil {
			return changed, err
		}
		adopting := s.SettingsSent == adoptSettings
		if !adopting && stamp > s.SettingsSent {
			body["settings"] = settingsDoc{data, stamp}
		}
		err = c.call(ctx, http.MethodPost, s.Server+"/v1/sync", string(token), body, &res)
		if errors.Is(err, ErrSignedOut) {
			s.Token, s.Email, s.Picture = nil, "", ""
			return changed, errors.Join(ErrSignedOut, c.Store.Put(stateKey, s))
		}
		if err != nil {
			return changed, err
		}
		applied, err := c.Store.Synced(sent, res.Changes)
		if err != nil {
			return changed, err
		}
		changed = changed || applied
		added, err := c.Store.AddHistory(res.History)
		if err != nil {
			return changed, err
		}
		changed = changed || added
		s.HistoryCursor = max(s.HistoryCursor, res.HistoryCursor)
		// A change saved while the request was in flight is newer than the
		// server's copy, and goes out next time.
		again := false
		_, current, err := c.Store.SettingsDoc()
		if err != nil {
			return changed, err
		}
		switch remote := res.Settings; {
		case remote != nil && (adopting || remote.UpdatedAt >= current):
			applied, err := c.Store.ApplySettings(remote.Data, remote.UpdatedAt)
			if err != nil {
				return changed, err
			}
			changed = changed || applied
			s.SettingsSent = remote.UpdatedAt
		case adopting:
			s.SettingsSent, again = 0, stamp > 0 // the account has none yet
		default:
			s.SettingsSent = stamp
		}
		s.Cursor, s.LastSync = res.Cursor, time.Now().Unix()
		if err := c.Store.Put(stateKey, s); err != nil {
			return changed, err
		}
		if !again && !res.More && len(sent) < batch {
			return changed, nil
		}
	}
}

func (c *Client) call(ctx context.Context, method, address, token string, body, out any) error {
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(raw)
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, address, reader)
	if err != nil {
		return err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	client := c.HTTP
	if client == nil {
		client = http.DefaultClient
	}
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusUnauthorized && token != "" {
		return ErrSignedOut
	}
	if res.StatusCode == http.StatusForbidden && token != "" {
		return errForbidden
	}
	if res.StatusCode/100 != 2 {
		var failure struct {
			Error string `json:"error"`
		}
		_ = json.NewDecoder(io.LimitReader(res.Body, 1<<16)).Decode(&failure)
		return fmt.Errorf("server answered %d %s", res.StatusCode, failure.Error)
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(io.LimitReader(res.Body, 16<<20)).Decode(out)
}

func random() string {
	b := make([]byte, 32)
	rand.Read(b) // never fails since Go 1.24
	return base64.RawURLEncoding.EncodeToString(b)
}
