package cloud

import (
	"context"
	"errors"
	"fmt"
	"net/url"
)

// A phone cannot listen on a loopback address while its browser is in front, and
// may even be stopped meanwhile. There the server returns the user through a
// link that opens the app, and the attempt is saved until that link arrives.

const linkKey = "signInByLink"

type linkAttempt struct {
	Server   string `json:"server"`
	State    string `json:"state"`
	Verifier string `json:"verifier"`
}

// SignInByLink opens the browser and waits for CompleteSignIn. A new attempt
// replaces one that was abandoned.
func (c *Client) SignInByLink(ctx context.Context, server, redirect string, openBrowser func(string) error) (err error) {
	server, err = CleanServer(server)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	done := make(chan error, 1)
	c.view.Lock()
	if c.cancelLink != nil {
		c.cancelLink()
	}
	c.cancelLink, c.linked, c.signingIn = cancel, done, true
	c.view.Unlock()
	defer func() {
		c.view.Lock()
		current := c.linked == done
		if current {
			c.cancelLink, c.linked, c.signingIn = nil, nil, false
		}
		c.view.Unlock()
		if current {
			c.setError(err)
		}
	}()

	if err := c.checkServer(ctx, server); err != nil {
		return err
	}
	attempt := linkAttempt{Server: server, State: random(), Verifier: random()}
	if err := c.Store.Put(linkKey, attempt); err != nil {
		return err
	}
	if err := openBrowser(startURL(server, redirect, attempt.State, attempt.Verifier)); err != nil {
		return fmt.Errorf("opening the browser: %w", err)
	}
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return errors.New("sign-in was not completed in the browser")
	}
}

// CompleteSignIn finishes the saved attempt with the link the server sent.
func (c *Client) CompleteSignIn(ctx context.Context, link string) error {
	u, err := url.Parse(link)
	if err != nil {
		return err
	}
	var attempt linkAttempt
	if err := c.Store.Get(linkKey, &attempt); err != nil {
		return err
	}
	q := u.Query()
	if attempt.State == "" || q.Get("state") != attempt.State || q.Get("code") == "" {
		return errors.New("this sign-in link has expired; start again from Vigil")
	}
	// The code works once, so the attempt does too.
	if err := c.Store.Put(linkKey, linkAttempt{}); err != nil {
		return err
	}
	err = c.finishSignIn(ctx, attempt.Server, q.Get("code"), attempt.Verifier)
	c.setError(err)
	c.view.Lock()
	defer c.view.Unlock()
	if c.linked != nil {
		select {
		case c.linked <- err:
		default:
		}
	}
	return err
}
