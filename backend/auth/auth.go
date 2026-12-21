// Package auth applies credentials to a prepared request and implements the
// OAuth2 token flows (client credentials, password, authorization code with
// optional PKCE, and refresh).
package auth

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"volley/backend/models"
)

// Apply adds the credentials described by a to the request. Values must
// already be interpolated. An explicit Authorization header set by the user
// always wins. hc is used for OAuth2 token requests and may be nil.
func Apply(ctx context.Context, a models.Auth, headers []models.KeyValue, rawURL string, hc *http.Client) ([]models.KeyValue, string, error) {
	add := func(k, v string) {
		headers = append(headers, models.KeyValue{Key: k, Value: v, Enabled: true})
	}
	switch a.Type {
	case "", models.AuthNone, models.AuthInherit:
		return headers, rawURL, nil
	case models.AuthBearer:
		if a.Token != "" && !hasHeader(headers, "Authorization") {
			add("Authorization", "Bearer "+a.Token)
		}
	case models.AuthBasic:
		if !hasHeader(headers, "Authorization") {
			raw := base64.StdEncoding.EncodeToString([]byte(a.Username + ":" + a.Password))
			add("Authorization", "Basic "+raw)
		}
	case models.AuthAPIKey:
		if a.KeyName == "" {
			return headers, rawURL, nil
		}
		if a.KeyIn == "query" {
			rawURL = addQuery(rawURL, a.KeyName, a.KeyValue)
		} else if !hasHeader(headers, a.KeyName) {
			add(a.KeyName, a.KeyValue)
		}
	case models.AuthOAuth2:
		if a.OAuth2 == nil {
			return headers, rawURL, errors.New("OAuth2 is not configured")
		}
		if hasHeader(headers, "Authorization") {
			return headers, rawURL, nil
		}
		tok, err := ensureToken(ctx, *a.OAuth2, hc)
		if err != nil {
			return headers, rawURL, err
		}
		prefix := tok.HeaderPrefix
		if prefix == "" {
			prefix = "Bearer"
		}
		add("Authorization", prefix+" "+tok.AccessToken)
	default:
		return headers, rawURL, errors.New("unknown auth type: " + a.Type)
	}
	return headers, rawURL, nil
}

func hasHeader(headers []models.KeyValue, name string) bool {
	for _, h := range headers {
		if h.Enabled && strings.EqualFold(strings.TrimSpace(h.Key), name) {
			return true
		}
	}
	return false
}

// addQuery appends key=value to the query string, before any fragment.
func addQuery(raw, key, value string) string {
	frag := ""
	if i := strings.IndexByte(raw, '#'); i >= 0 {
		raw, frag = raw[:i], raw[i:]
	}
	sep := "?"
	if strings.Contains(raw, "?") {
		sep = "&"
		if strings.HasSuffix(raw, "?") || strings.HasSuffix(raw, "&") {
			sep = ""
		}
	}
	return raw + sep + url.QueryEscape(key) + "=" + url.QueryEscape(value) + frag
}

// Resolve picks the effective auth for a request: the request's own setting
// unless it inherits, in which case the nearest ancestor that does not inherit
// wins. chain is ordered outermost (collection) first.
func Resolve(req models.Auth, chain []models.FolderMeta) models.Auth {
	if req.Type != "" && req.Type != models.AuthInherit {
		return req
	}
	for i := len(chain) - 1; i >= 0; i-- {
		t := chain[i].Auth.Type
		if t != "" && t != models.AuthInherit {
			return chain[i].Auth
		}
	}
	return models.Auth{Type: models.AuthNone}
}
