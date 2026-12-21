package executor

import (
	"context"
	"errors"
	"net/http"
	"sort"
	"strings"
	"time"

	"volley/backend/auth"
	"volley/backend/httpengine"
	"volley/backend/interpolate"
	"volley/backend/models"
)

// Prepared is a request that is ready to be sent, plus everything learned
// while preparing it.
type Prepared struct {
	Spec       httpengine.Spec
	Opts       httpengine.Options
	Resolver   *interpolate.Resolver
	Form       []models.FormField // resolved multipart fields
	Request    models.Request     // after the pre-request script
	EnvUpdates map[string]string
	Logs       []string
	Tests      []models.TestResult
}

// Prepare resolves a request into a Spec. It always returns a non-nil
// Prepared so callers can still show logs when err is set.
func Prepare(ctx context.Context, req models.Request, in Input) (*Prepared, error) {
	req.Normalize()
	p := &Prepared{EnvUpdates: map[string]string{}, Logs: []string{}, Tests: []models.TestResult{}}

	res := BuildResolver(in)
	p.Resolver = res
	p.Opts = httpengine.OptionsFromSettings(in.Settings, req.Settings, in.Jar)

	if strings.TrimSpace(req.PreScript) != "" {
		if err := runPre(&req, in, p); err != nil {
			p.Request = req
			return p, err
		}
	}
	p.Request = req

	rawURL := strings.TrimSpace(res.Expand(req.URL))
	if rawURL == "" {
		return p, errors.New("enter a URL to send a request")
	}

	headers := mergeHeaders(res, inheritedHeaders(in.Chain), req.Headers)

	body, err := buildBody(req.Body, res)
	if err != nil {
		return p, err
	}
	p.Form = body.form
	if len(body.data) > 0 || body.contentType != "" {
		if body.contentType != "" && !hasHeader(headers, "Content-Type") && len(body.data) > 0 {
			headers = append(headers, models.KeyValue{Key: "Content-Type", Value: body.contentType, Enabled: true})
		}
	}

	eff := auth.Resolve(req.Auth, in.Chain)
	eff = expandAuth(eff, res)
	var hc *http.Client
	if eff.Type == models.AuthOAuth2 {
		tr, terr := httpengine.NewTransport(p.Opts)
		if terr != nil {
			return p, terr
		}
		hc = &http.Client{Transport: tr, Timeout: 30 * time.Second}
		defer tr.CloseIdleConnections()
	}
	headers, rawURL, err = auth.Apply(ctx, eff, headers, rawURL, hc)
	if err != nil {
		return p, err
	}

	p.Spec = httpengine.Spec{
		Method:  strings.ToUpper(strings.TrimSpace(res.Expand(req.Method))),
		URL:     sanitizeURL(httpengine.NormalizeURL(rawURL)),
		Headers: headers,
		Body:    body.data,
	}
	if p.Spec.Method == "" {
		p.Spec.Method = "GET"
	}
	return p, nil
}

// BuildResolver layers the variable sources of in, lowest priority first:
// globals, collection and folder variables, the active environment and finally
// runtime overrides. Writes through the resolver land in a private copy of the
// overrides layer.
func BuildResolver(in Input) *interpolate.Resolver {
	overrides := map[string]string{}
	for k, v := range in.Overrides {
		overrides[k] = v
	}
	layers := []map[string]string{interpolate.Layer(in.Globals)}
	for _, m := range in.Chain {
		layers = append(layers, interpolate.Layer(m.Variables))
	}
	layers = append(layers, interpolate.Layer(in.Env), overrides)
	return interpolate.New(layers...)
}

// runPre runs the pre-request script and applies its changes to req.
func runPre(req *models.Request, in Input, p *Prepared) error {
	if in.Scripter == nil {
		p.Logs = append(p.Logs, "[pre-request script skipped: the scripting engine is not available]")
		return nil
	}
	before := headerMap(req.Headers)
	origBody := rawBodyText(req.Body)
	out := in.Scripter.Run("pre", req.PreScript, ScriptInput{
		Request: ScriptRequest{URL: req.URL, Method: req.Method, Headers: copyMap(before), Body: origBody},
		Env:     p.Resolver.Merged(),
	})
	p.Logs = append(p.Logs, out.Logs...)
	p.Tests = append(p.Tests, out.Tests...)
	applyEnv(p, out)
	if out.Error != "" {
		return errors.New("pre-request script error: " + out.Error)
	}
	req.URL = out.Request.URL
	req.Method = out.Request.Method
	req.Headers = applyHeaderMap(req.Headers, before, out.Request.Headers)
	if out.Request.Body != origBody {
		if !isRawMode(req.Body.Mode) {
			req.Body.Mode = models.BodyText
		}
		req.Body.Raw = out.Request.Body
	}
	return nil
}

func applyEnv(p *Prepared, out ScriptResult) {
	for k, v := range out.EnvSet {
		p.Resolver.Set(k, v)
		p.EnvUpdates[k] = v
	}
	for _, k := range out.EnvUnset {
		p.Resolver.Unset(k)
		delete(p.EnvUpdates, k)
	}
}

func rawBodyText(b models.Body) string {
	if isRawMode(b.Mode) {
		return b.Raw
	}
	return ""
}

func copyMap(m map[string]string) map[string]string {
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func headerMap(hs []models.KeyValue) map[string]string {
	m := map[string]string{}
	for _, h := range hs {
		if h.Enabled && h.Key != "" {
			m[h.Key] = h.Value
		}
	}
	return m
}

// applyHeaderMap merges the headers a script left behind into the original
// rows: removed keys disappear, changed values are updated, new keys are
// appended in sorted order.
func applyHeaderMap(orig []models.KeyValue, before, after map[string]string) []models.KeyValue {
	out := make([]models.KeyValue, 0, len(orig)+len(after))
	seen := map[string]bool{}
	for _, h := range orig {
		if !h.Enabled || h.Key == "" {
			out = append(out, h)
			continue
		}
		nv, ok := after[h.Key]
		if !ok {
			continue
		}
		seen[h.Key] = true
		if before[h.Key] != nv {
			h.Value = nv
		}
		out = append(out, h)
	}
	var added []string
	for k := range after {
		if !seen[k] {
			added = append(added, k)
		}
	}
	sort.Strings(added)
	for _, k := range added {
		out = append(out, models.KeyValue{Key: k, Value: after[k], Enabled: true})
	}
	return out
}

func inheritedHeaders(chain []models.FolderMeta) [][]models.KeyValue {
	out := make([][]models.KeyValue, 0, len(chain))
	for _, m := range chain {
		out = append(out, m.Headers)
	}
	return out
}

// mergeHeaders expands and merges header sets. A header defined in a later set
// replaces headers of the same name from earlier sets. Within one set
// duplicates are kept.
func mergeHeaders(r *interpolate.Resolver, inherited [][]models.KeyValue, own []models.KeyValue) []models.KeyValue {
	sets := append(append([][]models.KeyValue{}, inherited...), own)
	var out []models.KeyValue
	for _, set := range sets {
		names := map[string]bool{}
		var add []models.KeyValue
		for _, h := range set {
			key := strings.TrimSpace(r.Expand(h.Key))
			if !h.Enabled || key == "" {
				continue
			}
			names[strings.ToLower(key)] = true
			add = append(add, models.KeyValue{Key: key, Value: r.Expand(h.Value), Enabled: true})
		}
		if len(names) > 0 {
			kept := out[:0]
			for _, h := range out {
				if !names[strings.ToLower(h.Key)] {
					kept = append(kept, h)
				}
			}
			out = kept
		}
		out = append(out, add...)
	}
	return out
}

func hasHeader(hs []models.KeyValue, name string) bool {
	for _, h := range hs {
		if h.Enabled && strings.EqualFold(h.Key, name) {
			return true
		}
	}
	return false
}

func expandAuth(a models.Auth, r *interpolate.Resolver) models.Auth {
	a.Token = r.Expand(a.Token)
	a.Username = r.Expand(a.Username)
	a.Password = r.Expand(a.Password)
	a.KeyName = r.Expand(a.KeyName)
	a.KeyValue = r.Expand(a.KeyValue)
	if a.OAuth2 != nil {
		o := *a.OAuth2
		o.AuthURL = r.Expand(o.AuthURL)
		o.TokenURL = r.Expand(o.TokenURL)
		o.ClientID = r.Expand(o.ClientID)
		o.ClientSecret = r.Expand(o.ClientSecret)
		o.Scope = r.Expand(o.Scope)
		o.Username = r.Expand(o.Username)
		o.Password = r.Expand(o.Password)
		a.OAuth2 = &o
	}
	return a
}

// sanitizeURL percent-encodes characters Go would put on the wire raw (spaces
// and non ASCII bytes) while leaving existing escapes alone.
func sanitizeURL(raw string) string {
	var b strings.Builder
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		switch {
		case c == ' ':
			b.WriteString("%20")
		case c >= 0x80 || c < 0x20:
			b.WriteString("%" + strings.ToUpper(hexByte(c)))
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

func hexByte(c byte) string {
	const digits = "0123456789abcdef"
	return string([]byte{digits[c>>4], digits[c&0x0f]})
}
