package x6harness

import (
	"context"
	"errors"
	"os"
	"sync"
	"time"

	"github.com/yetone/magpie/internal/appdir"
)

// Status is what the page shows. Secrets are not included.
type Status struct {
	LoggedIn   bool   `json:"loggedIn"`
	Line       string `json:"line"`
	DeviceID   string `json:"deviceId,omitempty"`
	Org        string `json:"org,omitempty"`
	Balance    string `json:"balance,omitempty"`
	Currency   string `json:"currency,omitempty"`
	Points     string `json:"points,omitempty"`
	Models     int    `json:"models,omitempty"`
	Busy       bool   `json:"busy"`
	NeedsLogin bool   `json:"needsLogin,omitempty"`
	Error      string `json:"error,omitempty"`
}

// App is the install's harness session.
type App struct {
	Dir    string
	Client *Client
	// Resolve, when set, replaces the production line table. Tests use it.
	Resolve func(id string) (Line, error)
	mu      sync.Mutex
	access  string
	until   time.Time
	wallet  Wallet
	busy    bool
	needs   bool
	err     string
	stop    chan struct{}
	poll    bool
}

func (a *App) dir() string {
	if a.Dir != "" {
		return a.Dir
	}
	return appdir.Config()
}

func (a *App) client() *Client {
	if a.Client != nil {
		return a.Client
	}
	return &Client{}
}

// Status is the current account, without tokens or the API key.
func (a *App) Status() Status {
	a.mu.Lock()
	defer a.mu.Unlock()
	s, err := Load(a.dir())
	st := Status{Line: s.Line, DeviceID: s.DeviceID, Busy: a.busy, NeedsLogin: a.needs, Error: a.err}
	if err != nil {
		st.Error = err.Error()
		return st
	}
	if s.Line == "" {
		st.Line = CN.ID
	}
	st.LoggedIn = s.APIKey != ""
	st.Org = s.OrgName
	// Disk is the balance the account line shows, including right after a
	// restart. A wallet call replaces it. An empty in-memory wallet must
	// not hide the saved number, and a revoked refresh leaves it in place.
	st.Balance = string(s.Balance)
	st.Currency = s.Currency
	st.Points = string(s.Points)
	if a.wallet.AvailableBalance != "" {
		st.Balance = string(a.wallet.AvailableBalance)
		st.Currency = a.wallet.Currency
		st.Points = string(a.wallet.PointsRemaining)
		if st.Org == "" {
			st.Org = a.wallet.Name
		}
	}
	return st
}

// Login runs the browser authorization on lineID (cn, global, or auto)
// and saves the device key. open receives the authorize URL.
func (a *App) Login(ctx context.Context, lineID, deviceName, locale string, open func(string) error) (Status, error) {
	a.mu.Lock()
	if a.busy {
		a.mu.Unlock()
		return Status{}, errors.New("a login is already waiting")
	}
	a.busy = true
	a.err = ""
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		a.busy = false
		a.mu.Unlock()
	}()

	line, err := a.pick(ctx, lineID)
	if err != nil {
		return Status{}, err
	}
	s, err := Load(a.dir())
	if err != nil {
		return Status{}, err
	}
	if s.DeviceID == "" {
		if err := Write(a.dir(), s); err != nil {
			return Status{}, err
		}
		s, err = Load(a.dir())
		if err != nil {
			return Status{}, err
		}
	}
	s.Line = line.ID
	s.Pinned = lineID != "auto"
	if err := Write(a.dir(), s); err != nil {
		return Status{}, err
	}

	pending, raw, err := Begin(line, deviceName, locale)
	if err != nil {
		return Status{}, err
	}
	defer pending.Listen.Close()
	if err := open(raw); err != nil {
		return Status{}, err
	}
	tokens, err := Finish(ctx, a.client(), pending)
	if err != nil {
		return Status{}, err
	}
	s.RefreshToken = tokens.RefreshToken
	if err := Write(a.dir(), s); err != nil {
		return Status{}, err
	}
	a.mu.Lock()
	a.access = tokens.AccessToken
	a.until = time.Now().Add(time.Duration(tokens.ExpiresIn) * time.Second)
	a.needs = false
	a.mu.Unlock()

	cred, err := a.client().Credential(ctx, line, tokens.AccessToken, s.DeviceID, deviceName)
	if err != nil {
		return Status{}, err
	}
	if cred.Created {
		if cred.Secret == "" {
			return Status{}, errors.New("the X6 device key was created without a secret")
		}
		s.APIKey = cred.Secret
		s.KeyPrefix = cred.KeyPrefix
	} else if s.APIKey == "" {
		return Status{}, errors.New("this install's X6 key was already issued and the secret is only returned once")
	}
	if err := Write(a.dir(), s); err != nil {
		return Status{}, err
	}
	n, listErr := ApplyKey(line, s.APIKey)
	w, werr := a.client().Wallet(ctx, line, tokens.AccessToken, s.DeviceID)
	if werr == nil {
		s = a.keepWallet(s, w)
	}
	a.startPoll()
	st := a.Status()
	st.Models = n
	if listErr != nil {
		st.Error = listErr.Error()
	}
	return st, nil
}

func (a *App) pick(ctx context.Context, id string) (Line, error) {
	if a.Resolve != nil && id != "auto" {
		return a.Resolve(id)
	}
	if id == "auto" {
		cn, cnOK := Healthz(ctx, CN.Data)
		gl, glOK := Healthz(ctx, Global.Data)
		switch {
		case cnOK && glOK && gl < cn:
			return Global, nil
		case cnOK:
			return CN, nil
		case glOK:
			return Global, nil
		default:
			return Line{}, errors.New("neither X6 line answered")
		}
	}
	return LineByID(id)
}

// Logout revokes the harness session and deletes the local key. The
// device id is kept.
func (a *App) Logout(ctx context.Context) error {
	s, err := Load(a.dir())
	if err != nil {
		return err
	}
	line, _ := LineByID(s.Line)
	if s.RefreshToken != "" && line.Harness != "" {
		access := a.accessNow(ctx, line, s)
		_ = a.client().Logout(ctx, line, access, s.RefreshToken)
	}
	if _, err := ClearSecrets(a.dir()); err != nil {
		return err
	}
	if err := Unwire(); err != nil {
		return err
	}
	_ = DropKey()
	a.mu.Lock()
	a.access = ""
	a.wallet = Wallet{}
	a.needs = false
	a.mu.Unlock()
	return nil
}

func (a *App) accessNow(ctx context.Context, line Line, s Saved) string {
	a.mu.Lock()
	access, until := a.access, a.until
	a.mu.Unlock()
	if access != "" && time.Until(until) > 30*time.Second {
		return access
	}
	if s.RefreshToken == "" {
		return access
	}
	tok, err := a.client().Refresh(ctx, line, s.RefreshToken)
	if err != nil {
		var he *Error
		if errors.As(err, &he) && he.Action() == ActionLogin {
			a.mu.Lock()
			a.needs = true
			a.mu.Unlock()
		}
		return ""
	}
	s.RefreshToken = tok.RefreshToken
	_ = Write(a.dir(), s)
	a.mu.Lock()
	a.access = tok.AccessToken
	a.until = time.Now().Add(time.Duration(tok.ExpiresIn) * time.Second)
	a.needs = false
	a.mu.Unlock()
	return tok.AccessToken
}

// keepWallet remembers the balance beside the org name. The page reads it
// after the process restarts, before the next wallet call lands.
func (a *App) keepWallet(s Saved, w Wallet) Saved {
	s.OrgName = w.Name
	s.Balance = w.AvailableBalance
	s.Currency = w.Currency
	s.Points = w.PointsRemaining
	_ = Write(a.dir(), s)
	a.mu.Lock()
	a.wallet = w
	a.mu.Unlock()
	return s
}

// Stop ends the balance poll. Tests call it.
func (a *App) Stop() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.stop != nil {
		close(a.stop)
		a.stop = nil
		a.poll = false
	}
}

// Resume starts the balance poll when a refresh token is already stored.
func (a *App) Resume() {
	s, err := Load(a.dir())
	if err != nil || s.RefreshToken == "" {
		return
	}
	a.startPoll()
	go a.pollOnce()
}

func (a *App) startPoll() {
	a.mu.Lock()
	if a.poll {
		a.mu.Unlock()
		return
	}
	a.poll = true
	a.stop = make(chan struct{})
	stop := a.stop
	a.mu.Unlock()
	go a.pollLoop(stop)
}

func (a *App) pollLoop(stop chan struct{}) {
	wait := 60 * time.Second
	for {
		timer := time.NewTimer(wait)
		select {
		case <-stop:
			timer.Stop()
			return
		case <-timer.C:
		}
		err := a.pollOnce()
		var he *Error
		if errors.As(err, &he) && he.Action() == ActionBackoff {
			if wait < 16*time.Minute {
				wait *= 2
			}
			continue
		}
		wait = 60 * time.Second
	}
}

func (a *App) pollOnce() error {
	s, err := Load(a.dir())
	if err != nil || s.RefreshToken == "" {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	line, err := a.pick(ctx, s.Line)
	if err != nil {
		return err
	}
	access := a.accessNow(ctx, line, s)
	if access == "" {
		return nil
	}
	w, err := a.client().Wallet(ctx, line, access, s.DeviceID)
	if err != nil {
		return err
	}
	s, _ = Load(a.dir())
	a.keepWallet(s, w)
	return nil
}

// DeviceName is the name shown on the authorize page. It stays within
// 100 UTF-8 bytes.
func DeviceName() string {
	name := "Relay Launcher"
	if h, err := os.Hostname(); err == nil && h != "" {
		name += " " + h
	}
	b := []byte(name)
	if len(b) > 100 {
		b = b[:100]
	}
	return string(b)
}
