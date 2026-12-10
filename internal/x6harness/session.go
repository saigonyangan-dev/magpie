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
	// gen counts logins and logouts: a settle left behind by a logout or
	// a newer login stops instead of writing after them.
	gen    uint64
	models int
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
	st.Models = a.models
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
	a.gen++
	gen := a.gen
	a.models = 0
	a.mu.Unlock()
	// busy stays true until settle is done, so a second login waits for the
	// model list too; a login that fails here clears it as it returns.
	handed := false
	defer func() {
		if handed {
			return
		}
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
	if !cred.Created && s.APIKey == "" {
		// The secret is handed out once, so an install that lost its key (a
		// logout, an older build) could never sign in again on this device.
		// A new device id is a new key, and that one comes with its secret.
		id, err := newUUID()
		if err != nil {
			return Status{}, err
		}
		s.DeviceID = id
		if cred, err = a.client().Credential(ctx, line, tokens.AccessToken, s.DeviceID, deviceName); err != nil {
			return Status{}, err
		}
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
	// The device key is saved: the page can show its agents now. The model
	// list (up to 45 s) and the wallet used to hold this answer until they
	// were done, while the page read a state that drew them nowhere
	// (HANDOVER.md, P0 login freeze). They settle behind; the request's ctx
	// is over when the answer is, and settle times its own calls.
	handed = true
	go a.settle(gen, line, s.APIKey, tokens.AccessToken)
	st := a.Status()
	return st, nil
}

// settle loads the model list and the wallet behind an answer already given.
// gen says which login it belongs to: a logout or a newer login meanwhile
// stops it, and a logout is not left with a provider it saved.
func (a *App) settle(gen uint64, line Line, apiKey, access string) {
	defer func() {
		a.mu.Lock()
		if a.gen == gen {
			// a settle left behind by a logout or a newer login must not
			// clear the busy of the one now running
			a.busy = false
		}
		a.mu.Unlock()
	}()
	if !a.sameLogin(gen, apiKey) {
		return
	}
	n, err := ApplyKey(line, apiKey)
	a.mu.Lock()
	stale := a.gen != gen
	if !stale {
		a.models = n
		if err != nil {
			a.err = err.Error()
		}
	}
	a.mu.Unlock()
	if stale {
		// logged out meanwhile: the key is gone, so is its provider
		if s, e := Load(a.dir()); e == nil && s.APIKey == "" {
			_ = DropKey()
		}
		return
	}
	s, err := Load(a.dir())
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if w, werr := a.client().Wallet(ctx, line, access, s.DeviceID); werr == nil && a.sameLogin(gen, apiKey) {
		a.keepWallet(s, w)
	}
	if a.sameLogin(gen, apiKey) {
		a.startPoll()
	}
}

// sameLogin: the login that started settle is still the install's.
func (a *App) sameLogin(gen uint64, apiKey string) bool {
	a.mu.Lock()
	same := a.gen == gen
	a.mu.Unlock()
	if !same {
		return false
	}
	s, err := Load(a.dir())
	return err == nil && s.APIKey == apiKey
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
	// stops a settle still running behind the login: gen moves on, and the
	// empty key below keeps it from saving its provider again
	a.mu.Lock()
	a.gen++
	a.models = 0
	a.busy = false
	a.mu.Unlock()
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
