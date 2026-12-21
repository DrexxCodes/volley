# auth

Applies credentials to a prepared request and implements the OAuth 2.0 flows.

- `auth.go` `Apply` adds Bearer, Basic or API key credentials (header or query). An Authorization header the user set by hand always wins. `Resolve` picks the effective auth by walking up folders and collections for "inherit".
- `oauth.go` client credentials, password, authorization code with optional PKCE (a temporary localhost listener receives the redirect), and refresh. Tokens are cached in memory and refreshed before they expire.

Tested against a fake token server in `auth_test.go`, including the browser redirect.
