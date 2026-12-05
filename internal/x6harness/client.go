package x6harness

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client talks to one harness line. HTTP is optional; the default times out
// at 20s. Token exchange and the callback wait are bounded by the caller's
// context, not this client.
type Client struct {
	HTTP *http.Client
}

func (c *Client) http() *http.Client {
	if c != nil && c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: 20 * time.Second}
}

type envelope struct {
	Code    string          `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

// Tokens are a harness access and the refresh that replaces it.
type Tokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	TokenType    string `json:"token_type"`
}

// Credential is the device API key. Secret is set only when Created is true.
type Credential struct {
	Created       bool   `json:"created"`
	Secret        string `json:"secret"`
	APIKeyID      string `json:"api_key_id"`
	KeyPrefix     string `json:"key_prefix"`
	ProjectID     string `json:"project_id"`
	Name          string `json:"name"`
	DeviceName    string `json:"device_name"`
	CreatedAtUnix int64  `json:"created_at_unix"`
}

// Wallet is the organization balance and points for the device's key.
type Wallet struct {
	OrganizationID   string `json:"organization_id"`
	Name             string `json:"name"`
	AvailableBalance money  `json:"available_balance"`
	Currency         string `json:"currency"`
	PointsRemaining  money  `json:"points_remaining"`
	PlanName         string `json:"plan_name"`
}

// AuthorizeURL is the browser URL for this login.
func AuthorizeURL(line Line, redirect, challenge, state, deviceName, locale string) (string, error) {
	if err := CheckRedirect(redirect); err != nil {
		return "", err
	}
	if challenge == "" || len(challenge) < 43 || len(challenge) > 128 {
		return "", fmt.Errorf("harness.pkce_mismatch")
	}
	q := url.Values{}
	q.Set("redirect_uri", redirect)
	q.Set("code_challenge", challenge)
	q.Set("code_challenge_method", "S256")
	q.Set("state", state)
	if deviceName != "" {
		q.Set("device_name", deviceName)
	}
	if locale != "" {
		q.Set("locale", locale)
	}
	return line.AuthorizeURL() + "?" + q.Encode(), nil
}

func (c *Client) post(ctx context.Context, line Line, path string, access string, body any, out any) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, line.Harness+"/harness/v1"+path, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if access != "" {
		req.Header.Set("Authorization", "Bearer "+access)
	}
	return c.do(req, out)
}

func (c *Client) do(req *http.Request, out any) error {
	res, err := c.http().Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return err
	}
	var env envelope
	if json.Unmarshal(b, &env) != nil || env.Code == "" {
		return &Error{HTTP: res.StatusCode, Message: strings.TrimSpace(string(b))}
	}
	if env.Code != "ok" {
		return &Error{Code: env.Code, Message: env.Message, HTTP: res.StatusCode}
	}
	if out == nil || len(env.Data) == 0 || string(env.Data) == "null" {
		return nil
	}
	return json.Unmarshal(env.Data, out)
}

// Exchange turns an authorization code into harness tokens.
func (c *Client) Exchange(ctx context.Context, line Line, code, verifier, redirect string) (Tokens, error) {
	if err := checkVerifier(verifier); err != nil {
		return Tokens{}, err
	}
	var t Tokens
	err := c.post(ctx, line, "/auth/token", "", map[string]string{
		"code": code, "code_verifier": verifier, "redirect_uri": redirect,
	}, &t)
	return t, err
}

// Refresh rotates the refresh token. The previous refresh is then dead.
func (c *Client) Refresh(ctx context.Context, line Line, refresh string) (Tokens, error) {
	var t Tokens
	err := c.post(ctx, line, "/auth/refresh", "", map[string]string{"refresh_token": refresh}, &t)
	return t, err
}

// Logout revokes the session. A missing refresh still returns success
// from the server, which cannot revoke anything; callers still delete
// the local copy.
func (c *Client) Logout(ctx context.Context, line Line, access, refresh string) error {
	return c.post(ctx, line, "/auth/logout", access, map[string]string{"refresh_token": refresh}, nil)
}

// Credential asks for the device API key. The secret is present only when
// Created is true.
func (c *Client) Credential(ctx context.Context, line Line, access, deviceID, deviceName string) (Credential, error) {
	var cr Credential
	err := c.post(ctx, line, "/devices/credential", access, map[string]string{
		"device_id": deviceID, "device_name": deviceName, "project_id": "",
	}, &cr)
	return cr, err
}

// Wallet reads the balance for deviceID.
func (c *Client) Wallet(ctx context.Context, line Line, access, deviceID string) (Wallet, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, line.Harness+"/harness/v1/wallet?device_id="+url.QueryEscape(deviceID), nil)
	if err != nil {
		return Wallet{}, err
	}
	req.Header.Set("Authorization", "Bearer "+access)
	req.Header.Set("Accept", "application/json")
	var w Wallet
	err = c.do(req, &w)
	return w, err
}

// Healthz is GET {origin}/healthz. ok is an HTTP 200.
func Healthz(ctx context.Context, origin string) (time.Duration, bool) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(origin, "/")+"/healthz", nil)
	if err != nil {
		return 0, false
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, false
	}
	res.Body.Close()
	return time.Since(start), res.StatusCode == http.StatusOK
}
