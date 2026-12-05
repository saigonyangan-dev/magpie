package x6harness

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"
)

// Callback is what the loopback server received.
type Callback struct {
	Code  string
	State string
	Error string
}

// Listen starts the loopback callback on 127.0.0.1 and a free port.
// The redirect URI uses that address, never localhost. Close stops it.
func Listen() (*Listener, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	port := ln.Addr().(*net.TCPAddr).Port
	l := &Listener{
		redirect: fmt.Sprintf("http://127.0.0.1:%d%s", port, CallbackPath),
		done:     make(chan Callback, 1),
	}
	srv := &http.Server{Handler: http.HandlerFunc(l.serve)}
	l.srv = srv
	go srv.Serve(ln)
	l.ln = ln
	return l, nil
}

// Listener is one authorization callback.
type Listener struct {
	redirect string
	done     chan Callback
	once     sync.Once
	srv      *http.Server
	ln       net.Listener
}

// RedirectURI is the URI sent to authorize and to the token exchange.
func (l *Listener) RedirectURI() string { return l.redirect }

func (l *Listener) serve(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != CallbackPath {
		http.NotFound(w, r)
		return
	}
	q := r.URL.Query()
	cb := Callback{Code: q.Get("code"), State: q.Get("state"), Error: q.Get("error")}
	l.once.Do(func() { l.done <- cb })
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, "<!doctype html><title>Relay Launcher</title><p>Relay Launcher received the X6 login. You can close this tab.</p>")
}

// Wait returns the callback or ctx's error.
func (l *Listener) Wait(ctx context.Context) (Callback, error) {
	select {
	case cb := <-l.done:
		return cb, nil
	case <-ctx.Done():
		return Callback{}, ctx.Err()
	}
}

// Close stops the listener.
func (l *Listener) Close() {
	if l.srv != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = l.srv.Shutdown(ctx)
	}
	if l.ln != nil {
		_ = l.ln.Close()
	}
}

// Pending is one authorization waiting for its callback.
type Pending struct {
	Line     Line
	Verifier string
	State    string
	Redirect string
	Listen   *Listener
}

// Begin starts the loopback server and builds the browser URL.
func Begin(line Line, deviceName, locale string) (*Pending, string, error) {
	ln, err := Listen()
	if err != nil {
		return nil, "", err
	}
	verifier, err := NewVerifier()
	if err != nil {
		ln.Close()
		return nil, "", err
	}
	challenge, err := ChallengeS256(verifier)
	if err != nil {
		ln.Close()
		return nil, "", err
	}
	state, err := NewState()
	if err != nil {
		ln.Close()
		return nil, "", err
	}
	raw, err := AuthorizeURL(line, ln.RedirectURI(), challenge, state, deviceName, locale)
	if err != nil {
		ln.Close()
		return nil, "", err
	}
	return &Pending{Line: line, Verifier: verifier, State: state, Redirect: ln.RedirectURI(), Listen: ln}, raw, nil
}

// Finish checks state and exchanges the code. The listener is closed.
func Finish(ctx context.Context, c *Client, p *Pending) (Tokens, error) {
	defer p.Listen.Close()
	cb, err := p.Listen.Wait(ctx)
	if err != nil {
		return Tokens{}, err
	}
	if !StateOK(cb.State, p.State) {
		return Tokens{}, fmt.Errorf("harness.invalid_input")
	}
	if cb.Code == "" {
		if cb.Error != "" {
			return Tokens{}, fmt.Errorf("authorization denied")
		}
		return Tokens{}, fmt.Errorf("harness.code_invalid")
	}
	return c.Exchange(ctx, p.Line, cb.Code, p.Verifier, p.Redirect)
}
