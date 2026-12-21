package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"volley/backend/models"
)

func TestApplyStaticSchemes(t *testing.T) {
	ctx := context.Background()
	h, u, _ := Apply(ctx, models.Auth{Type: models.AuthBearer, Token: "abc"}, nil, "http://x", nil)
	if len(h) != 1 || h[0].Value != "Bearer abc" || u != "http://x" {
		t.Fatalf("bearer: %+v", h)
	}
	h, _, _ = Apply(ctx, models.Auth{Type: models.AuthBasic, Username: "ada", Password: "pw"}, nil, "http://x", nil)
	if h[0].Value != "Basic YWRhOnB3" {
		t.Fatalf("basic: %+v", h)
	}
	h, u, _ = Apply(ctx, models.Auth{Type: models.AuthAPIKey, KeyName: "api key", KeyValue: "a&b", KeyIn: "query"}, nil, "http://x/p?z=1#frag", nil)
	if len(h) != 0 || u != "http://x/p?z=1&api+key=a%26b#frag" {
		t.Fatalf("apikey query: %q %+v", u, h)
	}
	h, _, _ = Apply(ctx, models.Auth{Type: models.AuthAPIKey, KeyName: "X-Key", KeyValue: "v", KeyIn: "header"}, nil, "http://x", nil)
	if h[0].Key != "X-Key" {
		t.Fatalf("apikey header: %+v", h)
	}
	// An explicit Authorization header wins.
	own := []models.KeyValue{{Key: "authorization", Value: "mine", Enabled: true}}
	h, _, _ = Apply(ctx, models.Auth{Type: models.AuthBearer, Token: "abc"}, own, "http://x", nil)
	if len(h) != 1 || h[0].Value != "mine" {
		t.Fatalf("explicit header must win: %+v", h)
	}
}

func TestResolveInheritance(t *testing.T) {
	chain := []models.FolderMeta{
		{Name: "col", Auth: models.Auth{Type: models.AuthBearer, Token: "col"}},
		{Name: "folder", Auth: models.Auth{Type: models.AuthInherit}},
	}
	if a := Resolve(models.Auth{Type: models.AuthInherit}, chain); a.Token != "col" {
		t.Fatalf("inherit: %+v", a)
	}
	if a := Resolve(models.Auth{Type: models.AuthNone}, chain); a.Type != models.AuthNone {
		t.Fatalf("explicit none: %+v", a)
	}
	chain[1].Auth = models.Auth{Type: models.AuthBasic, Username: "f"}
	if a := Resolve(models.Auth{}, chain); a.Type != models.AuthBasic {
		t.Fatalf("nearest wins: %+v", a)
	}
	if a := Resolve(models.Auth{Type: models.AuthInherit}, nil); a.Type != models.AuthNone {
		t.Fatalf("no parent: %+v", a)
	}
}

func tokenServer(t *testing.T, calls *int32) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(calls, 1)
		_ = r.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("grant_type") {
		case "client_credentials":
			user, pass, ok := r.BasicAuth()
			if !ok || user != "cid" || pass != "sec" {
				w.WriteHeader(401)
				_, _ = w.Write([]byte(`{"error":"invalid_client","error_description":"bad creds"}`))
				return
			}
			_, _ = w.Write([]byte(`{"access_token":"cc-token","token_type":"Bearer","expires_in":3600,"refresh_token":"r1"}`))
		case "password":
			if r.Form.Get("client_id") != "cid" || r.Form.Get("username") != "ada" {
				w.WriteHeader(400)
				return
			}
			_, _ = w.Write([]byte(`{"access_token":"pw-token","expires_in":"60"}`))
		case "refresh_token":
			_, _ = w.Write([]byte(`{"access_token":"refreshed","expires_in":3600}`))
		case "authorization_code":
			if r.Form.Get("code") != "the-code" || r.Form.Get("code_verifier") == "" {
				w.WriteHeader(400)
				_, _ = w.Write([]byte(`{"error":"invalid_grant"}`))
				return
			}
			_, _ = w.Write([]byte(`{"access_token":"code-token","expires_in":3600}`))
		}
	}))
}

func TestOAuthClientCredentialsPasswordRefresh(t *testing.T) {
	var calls int32
	srv := tokenServer(t, &calls)
	defer srv.Close()
	ctx := context.Background()

	cfg := models.OAuth2{GrantType: "client_credentials", TokenURL: srv.URL, ClientID: "cid", ClientSecret: "sec", Scope: "read"}
	tok, err := Fetch(ctx, cfg, nil, nil)
	if err != nil || tok.AccessToken != "cc-token" || tok.RefreshToken != "r1" || tok.ExpiresAt == 0 {
		t.Fatalf("client credentials: %+v %v", tok, err)
	}
	bad := cfg
	bad.ClientSecret = "wrong"
	if _, err := Fetch(ctx, bad, nil, nil); err == nil || !strings.Contains(err.Error(), "bad creds") {
		t.Fatalf("expected the server's error text, got %v", err)
	}

	pw := models.OAuth2{GrantType: "password", TokenURL: srv.URL, ClientID: "cid", ClientAuth: "body", Username: "ada", Password: "x"}
	tok, err = Fetch(ctx, pw, nil, nil)
	if err != nil || tok.AccessToken != "pw-token" {
		t.Fatalf("password: %+v %v", tok, err)
	}
	ref, err := Refresh(ctx, models.OAuth2{TokenURL: srv.URL, ClientID: "cid", ClientAuth: "body", RefreshToken: "r1"}, nil)
	if err != nil || ref.AccessToken != "refreshed" {
		t.Fatalf("refresh: %+v %v", ref, err)
	}

	// Apply fetches once, then reuses the cached token.
	atomic.StoreInt32(&calls, 0)
	a := models.Auth{Type: models.AuthOAuth2, OAuth2: &models.OAuth2{GrantType: "client_credentials", TokenURL: srv.URL, ClientID: "cid", ClientSecret: "sec", Scope: "cache-test"}}
	for i := 0; i < 3; i++ {
		h, _, err := Apply(ctx, a, nil, "http://x", nil)
		if err != nil || h[0].Value != "Bearer cc-token" {
			t.Fatalf("apply %d: %+v %v", i, h, err)
		}
	}
	if calls != 1 {
		t.Fatalf("token endpoint called %d times, want 1", calls)
	}
	// A stored, still valid token is used without any network call.
	a.OAuth2.AccessToken = "stored"
	a.OAuth2.ExpiresAt = time.Now().Add(time.Hour).Unix()
	h, _, _ := Apply(ctx, a, nil, "http://x", nil)
	if h[0].Value != "Bearer stored" || calls != 1 {
		t.Fatalf("stored token: %+v calls=%d", h, calls)
	}
	// The authorization code grant needs an interactive token.
	code := models.Auth{Type: models.AuthOAuth2, OAuth2: &models.OAuth2{GrantType: "authorization_code", TokenURL: srv.URL}}
	if _, _, err := Apply(ctx, code, nil, "http://x", nil); err == nil || !strings.Contains(err.Error(), "Get new access token") {
		t.Fatalf("expected a hint, got %v", err)
	}
}

func TestOAuthAuthorizationCodePKCE(t *testing.T) {
	var calls int32
	srv := tokenServer(t, &calls)
	defer srv.Close()

	open := func(authURL string) error {
		u, err := url.Parse(authURL)
		if err != nil {
			return err
		}
		q := u.Query()
		if q.Get("response_type") != "code" || q.Get("code_challenge_method") != "S256" || q.Get("code_challenge") == "" {
			t.Errorf("authorization URL: %s", authURL)
		}
		// Simulate the browser being redirected back to the local callback.
		go func() {
			cb := q.Get("redirect_uri") + "?code=the-code&state=" + url.QueryEscape(q.Get("state"))
			if res, err := http.Get(cb); err == nil {
				res.Body.Close()
			}
		}()
		return nil
	}
	cfg := models.OAuth2{GrantType: "authorization_code", AuthURL: "https://idp.test/authorize", TokenURL: srv.URL,
		ClientID: "cid", ClientAuth: "body", UsePKCE: true, RedirectPort: 48765}
	tok, err := Fetch(context.Background(), cfg, nil, open)
	if err != nil || tok.AccessToken != "code-token" {
		t.Fatalf("code flow: %+v %v", tok, err)
	}
	if _, err := Fetch(context.Background(), cfg, nil, nil); err == nil {
		t.Fatal("missing browser opener must fail")
	}
}
