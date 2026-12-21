package auth

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"volley/backend/internal/ids"
	"volley/backend/models"
)

var (
	cacheMu sync.Mutex
	cache   = map[string]models.OAuth2{}
)

func cacheKey(c models.OAuth2) string {
	return strings.Join([]string{c.GrantType, c.TokenURL, c.ClientID, c.Scope, c.Username}, "|")
}

func valid(c models.OAuth2) bool {
	return c.AccessToken != "" && (c.ExpiresAt == 0 || time.Now().Unix()+10 < c.ExpiresAt)
}

// ensureToken returns a usable token for cfg: the stored one, a cached one, a
// refreshed one or a newly fetched one (for non interactive grants).
func ensureToken(ctx context.Context, cfg models.OAuth2, hc *http.Client) (models.OAuth2, error) {
	if valid(cfg) {
		return cfg, nil
	}
	cacheMu.Lock()
	c, ok := cache[cacheKey(cfg)]
	cacheMu.Unlock()
	if ok && valid(c) {
		c.HeaderPrefix = cfg.HeaderPrefix
		return c, nil
	}
	if cfg.RefreshToken != "" {
		if t, err := Refresh(ctx, cfg, hc); err == nil {
			remember(t)
			return t, nil
		}
	}
	switch cfg.GrantType {
	case "client_credentials", "password":
		t, err := Fetch(ctx, cfg, hc, nil)
		if err != nil {
			return cfg, err
		}
		remember(t)
		return t, nil
	}
	return cfg, errors.New("the OAuth2 access token is missing or expired: open the Auth tab and choose Get new access token")
}

func remember(t models.OAuth2) {
	cacheMu.Lock()
	cache[cacheKey(t)] = t
	cacheMu.Unlock()
}

// Fetch obtains a new token for cfg. openURL is only needed for the
// authorization_code grant and should open the URL in the user's browser.
func Fetch(ctx context.Context, cfg models.OAuth2, hc *http.Client, openURL func(string) error) (models.OAuth2, error) {
	if cfg.TokenURL == "" {
		return cfg, errors.New("token URL is required")
	}
	switch cfg.GrantType {
	case "client_credentials":
		form := url.Values{"grant_type": {"client_credentials"}}
		if cfg.Scope != "" {
			form.Set("scope", cfg.Scope)
		}
		return tokenRequest(ctx, cfg, hc, form)
	case "password":
		form := url.Values{"grant_type": {"password"}, "username": {cfg.Username}, "password": {cfg.Password}}
		if cfg.Scope != "" {
			form.Set("scope", cfg.Scope)
		}
		return tokenRequest(ctx, cfg, hc, form)
	case "authorization_code":
		return authorizeCode(ctx, cfg, hc, openURL)
	}
	return cfg, errors.New("unsupported OAuth2 grant type: " + cfg.GrantType)
}

// Refresh exchanges the refresh token for a new access token.
func Refresh(ctx context.Context, cfg models.OAuth2, hc *http.Client) (models.OAuth2, error) {
	if cfg.RefreshToken == "" {
		return cfg, errors.New("no refresh token")
	}
	form := url.Values{"grant_type": {"refresh_token"}, "refresh_token": {cfg.RefreshToken}}
	if cfg.Scope != "" {
		form.Set("scope", cfg.Scope)
	}
	return tokenRequest(ctx, cfg, hc, form)
}

func tokenRequest(ctx context.Context, cfg models.OAuth2, hc *http.Client, form url.Values) (models.OAuth2, error) {
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	useBasic := cfg.ClientAuth != "body" && cfg.ClientSecret != ""
	if !useBasic {
		if cfg.ClientID != "" {
			form.Set("client_id", cfg.ClientID)
		}
		if cfg.ClientSecret != "" {
			form.Set("client_secret", cfg.ClientSecret)
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return cfg, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	if useBasic {
		req.SetBasicAuth(cfg.ClientID, cfg.ClientSecret)
	}
	res, err := hc.Do(req)
	if err != nil {
		return cfg, fmt.Errorf("token request failed: %w", err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	var body struct {
		AccessToken  string `json:"access_token"`
		TokenType    string `json:"token_type"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    any    `json:"expires_in"`
		Error        string `json:"error"`
		Description  string `json:"error_description"`
	}
	_ = json.Unmarshal(raw, &body)
	if res.StatusCode < 200 || res.StatusCode > 299 || body.Error != "" || body.AccessToken == "" {
		msg := strings.TrimSpace(body.Error + " " + body.Description)
		if msg == "" {
			msg = strings.TrimSpace(string(raw))
			if len(msg) > 200 {
				msg = msg[:200]
			}
		}
		return cfg, fmt.Errorf("token endpoint returned HTTP %d: %s", res.StatusCode, msg)
	}
	out := cfg
	out.AccessToken = body.AccessToken
	out.TokenType = body.TokenType
	if body.RefreshToken != "" {
		out.RefreshToken = body.RefreshToken
	}
	out.ExpiresAt = 0
	switch v := body.ExpiresIn.(type) {
	case float64:
		out.ExpiresAt = time.Now().Unix() + int64(v)
	case string:
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			out.ExpiresAt = time.Now().Unix() + n
		}
	}
	return out, nil
}

type codeResult struct {
	code string
	err  error
}

func authorizeCode(ctx context.Context, cfg models.OAuth2, hc *http.Client, openURL func(string) error) (models.OAuth2, error) {
	if cfg.AuthURL == "" {
		return cfg, errors.New("authorization URL is required")
	}
	if openURL == nil {
		return cfg, errors.New("cannot open a browser from here")
	}
	port := cfg.RedirectPort
	if port == 0 {
		port = 8765
	}
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return cfg, fmt.Errorf("cannot listen on port %d for the OAuth callback: %w", port, err)
	}
	defer ln.Close()
	redirect := fmt.Sprintf("http://127.0.0.1:%d/callback", ln.Addr().(*net.TCPAddr).Port)

	state := ids.String(24)
	q := url.Values{
		"response_type": {"code"}, "client_id": {cfg.ClientID},
		"redirect_uri": {redirect}, "state": {state},
	}
	if cfg.Scope != "" {
		q.Set("scope", cfg.Scope)
	}
	verifier := ""
	if cfg.UsePKCE {
		verifier = ids.String(64)
		sum := sha256.Sum256([]byte(verifier))
		q.Set("code_challenge", base64.RawURLEncoding.EncodeToString(sum[:]))
		q.Set("code_challenge_method", "S256")
	}
	authURL := cfg.AuthURL
	if strings.Contains(authURL, "?") {
		authURL += "&" + q.Encode()
	} else {
		authURL += "?" + q.Encode()
	}

	ch := make(chan codeResult, 1)
	send := func(r codeResult) {
		select {
		case ch <- r:
		default:
		}
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		qs := r.URL.Query()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		switch {
		case qs.Get("error") != "":
			fmt.Fprint(w, callbackPage("Authorization failed: "+qs.Get("error")))
			send(codeResult{err: fmt.Errorf("authorization failed: %s %s", qs.Get("error"), qs.Get("error_description"))})
		case qs.Get("state") != state:
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, callbackPage("State mismatch. Close this tab and try again."))
			send(codeResult{err: errors.New("authorization state mismatch")})
		default:
			fmt.Fprint(w, callbackPage("Authorized. You can close this tab and return to Volley."))
			send(codeResult{code: qs.Get("code")})
		}
	})
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = srv.Serve(ln) }()
	defer srv.Close()

	if err := openURL(authURL); err != nil {
		return cfg, fmt.Errorf("cannot open the browser: %w", err)
	}
	var res codeResult
	select {
	case res = <-ch:
	case <-time.After(5 * time.Minute):
		return cfg, errors.New("timed out waiting for the browser authorization")
	case <-ctx.Done():
		return cfg, ctx.Err()
	}
	if res.err != nil {
		return cfg, res.err
	}
	form := url.Values{"grant_type": {"authorization_code"}, "code": {res.code}, "redirect_uri": {redirect}}
	if verifier != "" {
		form.Set("code_verifier", verifier)
	}
	return tokenRequest(ctx, cfg, hc, form)
}

func callbackPage(msg string) string {
	return "<!doctype html><meta charset=utf-8><title>Volley</title>" +
		"<body style=\"font-family:system-ui;background:#0b0f0d;color:#e6f0ea;display:grid;place-items:center;height:100vh\">" +
		"<p style=\"font-size:18px\">" + html.EscapeString(msg) + "</p></body>"
}
