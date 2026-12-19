package x6harness

import (
	"context"
	"errors"
	"log"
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
	// Waiting is a login whose browser page is out and whose callback has
	// not come yet; LoginURL is that page, for 重新打开 and 复制链接.
	Waiting  bool   `json:"waiting,omitempty"`
	LoginURL string `json:"loginURL,omitempty"`
}

// ErrLoginCancelled is what a Login stopped by CancelLogin returns.
var ErrLoginCancelled = errors.New("the X6 login was cancelled")

// waitingLogin is the login whose browser page is out.
type waitingLogin struct {
	url       string
	cancel    context.CancelFunc
	cancelled bool          // under App.mu: CancelLogin, not the request, ended it
	done      chan struct{} // closed once its Login has returned and busy is settled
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
	// wait is the login waiting for its browser callback, nil otherwise.
	wait *waitingLogin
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
	if a.wait != nil {
		// a login under way, cancellable; its page once it is made
		st.Waiting = true
		st.LoginURL = a.wait.url
	}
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
// and saves the device key. open receives the authorize URL. A Login
// while another waits for its browser opens that one's page again and
// answers at once: the first Login still finishes it.
func (a *App) Login(ctx context.Context, lineID, deviceName, locale string, open func(string) error) (Status, error) {
	a.mu.Lock()
	if a.busy {
		w := a.wait
		url := ""
		if w != nil {
			url = w.url
		}
		a.mu.Unlock()
		if w == nil {
			return Status{}, errors.New("a login is already waiting")
		}
		if url == "" {
			return a.Status(), nil // its page is not made yet; it opens itself
		}
		if err := open(url); err != nil {
			return a.Status(), err
		}
		return a.Status(), nil
	}
	a.busy = true
	a.err = ""
	a.gen++
	gen := a.gen
	a.models = 0
	// cancellable from here until the browser's callback is in (CancelLogin);
	// the page it opens is set once Begin has made it
	wctx, wcancel := context.WithCancel(ctx)
	defer wcancel()
	wait := &waitingLogin{cancel: wcancel, done: make(chan struct{})}
	a.wait = wait
	a.mu.Unlock()
	// busy stays true until settle is done, so a second login waits for the
	// model list too; a login that fails here clears it as it returns.
	// A CancelLogin waits for done, which closes after busy is cleared.
	handed := false
	defer func() {
		a.mu.Lock()
		if a.wait == wait {
			a.wait = nil
		}
		if !handed {
			a.busy = false
		}
		a.mu.Unlock()
		close(wait.done)
	}()
	// a step that fails after CancelLogin says it was cancelled
	stopped := func(err error) error {
		a.mu.Lock()
		c := wait.cancelled
		a.mu.Unlock()
		if c {
			return ErrLoginCancelled
		}
		return err
	}

	line, err := a.pick(wctx, lineID)
	if err != nil {
		return Status{}, stopped(err)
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
	a.mu.Lock()
	wait.url = raw
	cancelled := wait.cancelled
	a.mu.Unlock()
	if cancelled {
		return Status{}, ErrLoginCancelled
	}
	// A browser that did not start is not the end of the login: the page
	// shows the link to open again, copy, or cancel while it waits.
	if err := open(raw); err != nil {
		log.Printf("x6 login: opening the browser: %v", err)
	}
	tokens, err := Finish(wctx, a.client(), pending)
	a.mu.Lock()
	cancelled = wait.cancelled
	if a.wait == wait {
		a.wait = nil // no longer waiting for the browser
	}
	a.mu.Unlock()
	if err != nil {
		if cancelled {
			return Status{}, ErrLoginCancelled
		}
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

// CancelLogin stops the login waiting for its browser callback: its
// listener closes and busy is cleared before this returns, so Login can
// be pressed again at once. False when no login was waiting.
func (a *App) CancelLogin() bool {
	a.mu.Lock()
	w := a.wait
	if w != nil {
		w.cancelled = true
		a.wait = nil
	}
	a.mu.Unlock()
	if w == nil {
		return false
	}
	w.cancel()
	select {
	case <-w.done:
	case <-time.After(5 * time.Second):
	}
	return true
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
	// a login still waiting for its browser ends first
	a.CancelLogin()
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
