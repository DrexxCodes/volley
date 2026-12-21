package api

import (
	"context"
	"errors"
	"net/http"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"volley/backend/auth"
	"volley/backend/executor"
	"volley/backend/httpengine"
	"volley/backend/importers"
	"volley/backend/models"
	"volley/backend/snippets"
)

// input builds the execution context for a request at the given tree path
// ("" for an unsaved draft).
func (s *Service) input(path string) executor.Input {
	st := s.stores()
	in := executor.Input{
		Settings: s.settings.Get(),
		Jar:      s.cookieJar(),
		Scripter: s.opts.Scripter,
	}
	if path != "" {
		in.Chain = st.cols.Chain(path)
	}
	if g, err := st.envs.Globals(); err == nil {
		in.Globals = g.Variables
	}
	if id := in.Settings.ActiveEnvironment; id != "" {
		if e, err := st.envs.Get(id); err == nil {
			in.Env = e.Variables
		}
	}
	return in
}

// execute runs a request, stores the variables it captured and optionally
// records it in the history.
func (s *Service) execute(ctx context.Context, req models.Request, path string, record bool) *models.Response {
	req.Normalize()
	resp := executor.Run(ctx, req, s.input(path))
	if len(resp.EnvUpdates) > 0 {
		s.persistEnvUpdates(resp.EnvUpdates)
	}
	if record && !resp.Cancelled {
		_, _ = s.history.Add(models.HistoryEntry{
			Request: req, Path: path, Status: resp.Status, StatusText: resp.StatusText,
			TimeMs: resp.Timing.Total, Size: resp.Size, Error: resp.Error,
		})
	}
	return resp
}

// persistEnvUpdates writes variables set by scripts and captures into the
// active environment, or into the globals when no environment is active.
func (s *Service) persistEnvUpdates(updates map[string]string) {
	s.envMu.Lock()
	defer s.envMu.Unlock()
	st := s.stores()
	if id := s.settings.Get().ActiveEnvironment; id != "" {
		if env, err := st.envs.Get(id); err == nil {
			env.Variables = applyUpdates(env.Variables, updates)
			_, _ = st.envs.Save(env)
			return
		}
	}
	g, err := st.envs.Globals()
	if err != nil {
		return
	}
	g.Variables = applyUpdates(g.Variables, updates)
	_ = st.envs.SaveGlobals(g)
}

func applyUpdates(vars []models.KeyValue, updates map[string]string) []models.KeyValue {
	keys := make([]string, 0, len(updates))
	for k := range updates {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		found := false
		for i := range vars {
			if vars[i].Key == k {
				vars[i].Value, vars[i].Enabled, found = updates[k], true, true
				break
			}
		}
		if !found {
			vars = append(vars, models.KeyValue{Key: k, Value: updates[k], Enabled: true})
		}
	}
	return vars
}

// SendRequest sends a request. path is the saved request path ("" for a
// draft) and is used to resolve inherited headers, auth and variables. runID
// lets the UI cancel the request with Cancel.
func (s *Service) SendRequest(req models.Request, path, runID string) *models.Response {
	ctx, done := s.register(runID)
	defer done()
	return s.execute(ctx, req, path, true)
}

const introspectionQuery = `query IntrospectionQuery { __schema { queryType { name } mutationType { name } subscriptionType { name } types { ...FullType } directives { name description locations args { ...InputValue } } } }
fragment FullType on __Type { kind name description fields(includeDeprecated: true) { name description args { ...InputValue } type { ...TypeRef } isDeprecated deprecationReason } inputFields { ...InputValue } interfaces { ...TypeRef } enumValues(includeDeprecated: true) { name description isDeprecated deprecationReason } possibleTypes { ...TypeRef } }
fragment InputValue on __InputValue { name description type { ...TypeRef } defaultValue }
fragment TypeRef on __Type { kind name ofType { kind name ofType { kind name ofType { kind name ofType { kind name ofType { kind name ofType { kind name ofType { kind name } } } } } } } }`

// GraphQLIntrospect sends the standard introspection query to the request's
// URL, with the request's headers and auth.
func (s *Service) GraphQLIntrospect(req models.Request, path string) *models.Response {
	req.Method = "POST"
	req.Body = models.Body{Mode: models.BodyGraphQL, GraphQL: &models.GraphQLBody{Query: introspectionQuery}}
	req.PreScript, req.PostScript = "", ""
	req.Assertions, req.Captures = nil, nil
	ctx, done := s.register("")
	defer done()
	return s.execute(ctx, req, path, false)
}

// ParseCurl converts a cURL command into a request.
func (s *Service) ParseCurl(text string) (models.Request, error) {
	req, err := importers.ParseCurl(text)
	if err != nil {
		return req, err
	}
	return req, nil
}

// SnippetLanguages lists the code generation targets.
func (s *Service) SnippetLanguages() []models.SnippetLanguage { return snippets.Languages() }

// GenerateSnippet renders the request (variables resolved, auth applied) as
// code. Scripts are not run.
func (s *Service) GenerateSnippet(lang string, req models.Request, path string) (string, error) {
	req.PreScript, req.PostScript = "", ""
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	prep, err := executor.Prepare(ctx, req, s.input(path))
	if err != nil {
		return "", err
	}
	in := snippets.Input{
		Method: prep.Spec.Method, URL: prep.Spec.URL, Headers: prep.Spec.Headers, Form: prep.Form,
	}
	switch {
	case req.Body.Mode == models.BodyBinary:
		in.Binary = true
	case len(prep.Spec.Body) > 0 && len(prep.Form) == 0:
		if utf8.Valid(prep.Spec.Body) {
			in.Body = string(prep.Spec.Body)
		} else {
			in.Binary = true
		}
	}
	return snippets.Generate(lang, in)
}

// FetchOAuth2Token runs the configured OAuth2 flow and returns the
// configuration with the new token filled in. The authorization code flow
// opens the system browser and waits for the redirect on localhost.
func (s *Service) FetchOAuth2Token(cfg models.OAuth2, path string) (models.OAuth2, error) {
	res := executor.BuildResolver(s.input(path))
	cfg.AuthURL = res.Expand(cfg.AuthURL)
	cfg.TokenURL = res.Expand(cfg.TokenURL)
	cfg.ClientID = res.Expand(cfg.ClientID)
	cfg.ClientSecret = res.Expand(cfg.ClientSecret)
	cfg.Scope = res.Expand(cfg.Scope)
	cfg.Username = res.Expand(cfg.Username)
	cfg.Password = res.Expand(cfg.Password)
	if missing := res.Missing(); len(missing) > 0 {
		return cfg, errors.New("unresolved variables: " + strings.Join(missing, ", "))
	}
	opts := httpengine.OptionsFromSettings(s.settings.Get(), models.RequestSettings{}, nil)
	tr, err := httpengine.NewTransport(opts)
	if err != nil {
		return cfg, err
	}
	defer tr.CloseIdleConnections()
	hc := &http.Client{Transport: tr, Timeout: 30 * time.Second}
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Minute)
	defer cancel()
	return auth.Fetch(ctx, cfg, hc, s.opts.OpenURL)
}
