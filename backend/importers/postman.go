package importers

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"volley/backend/models"
)

type postmanCtx struct {
	warnings map[string]bool
}

func (c *postmanCtx) warn(msg string) { c.warnings[msg] = true }

func parsePostman(text string) (*Result, error) {
	var root map[string]any
	if err := json.Unmarshal([]byte(text), &root); err != nil {
		return nil, errors.New("invalid Postman JSON: " + err.Error())
	}
	res := &Result{Format: FormatPostman}
	// Environment or globals file.
	if root["item"] == nil && root["values"] != nil {
		env := models.Environment{Name: asString(root["name"]), Variables: []models.KeyValue{}}
		if env.Name == "" {
			env.Name = "Imported environment"
		}
		for _, v := range asSlice(root["values"]) {
			m := asMap(v)
			if m == nil || asString(m["key"]) == "" {
				continue
			}
			enabled := true
			if e, ok := m["enabled"].(bool); ok {
				enabled = e
			}
			env.Variables = append(env.Variables, models.KeyValue{
				Key: asString(m["key"]), Value: asString(m["value"]), Enabled: enabled,
				Secret: asString(m["type"]) == "secret",
			})
		}
		res.Environments = []models.Environment{env}
		return res, nil
	}
	info := asMap(root["info"])
	if info == nil || root["item"] == nil {
		return nil, errors.New("this does not look like a Postman collection")
	}
	ctx := &postmanCtx{warnings: map[string]bool{}}
	name := asString(info["name"])
	if name == "" {
		name = "Imported collection"
	}
	b := newBundle(name)
	b.Meta.Description = descriptionText(info["description"])
	b.Meta.Variables = postmanVariables(root["variable"])
	b.Meta.Auth = postmanAuth(root["auth"], ctx, true)
	b.Meta.Headers = []models.KeyValue{}
	if hasScripts(root["event"]) {
		ctx.warn("Collection level scripts were not imported (Postman pm.* scripts are not compatible).")
	}
	postmanItems(&b, asSlice(root["item"]), ctx)
	res.Bundles = []models.Bundle{b}
	for w := range ctx.warnings {
		res.Warnings = append(res.Warnings, w)
	}
	sortStrings(res.Warnings)
	return res, nil
}

func postmanItems(parent *models.Bundle, items []any, ctx *postmanCtx) {
	for _, it := range items {
		m := asMap(it)
		if m == nil {
			continue
		}
		name := asString(m["name"])
		if sub := asSlice(m["item"]); m["item"] != nil {
			f := newBundle(orDefault(name, "Folder"))
			f.Meta.Description = descriptionText(m["description"])
			f.Meta.Auth = postmanAuth(m["auth"], ctx, true)
			if hasScripts(m["event"]) {
				ctx.warn("Folder level scripts were not imported (Postman pm.* scripts are not compatible).")
			}
			postmanItems(&f, sub, ctx)
			parent.Folders = append(parent.Folders, f)
			continue
		}
		reqMap := asMap(m["request"])
		if reqMap == nil {
			continue
		}
		parent.Requests = append(parent.Requests, postmanRequest(orDefault(name, "Request"), m, reqMap, ctx))
	}
}

func postmanRequest(name string, item, rm map[string]any, ctx *postmanCtx) models.Request {
	rawURL, params := postmanURL(rm["url"])
	req := newRequest(name, orDefault(asString(rm["method"]), "GET"), rawURL)
	if len(params) > 0 {
		req.Params = params
	}
	req.Docs = descriptionText(rm["description"])
	for _, h := range asSlice(rm["header"]) {
		hm := asMap(h)
		if hm == nil || asString(hm["key"]) == "" {
			continue
		}
		req.Headers = append(req.Headers, models.KeyValue{
			Key: asString(hm["key"]), Value: asString(hm["value"]), Enabled: !asBool(hm["disabled"]),
		})
	}
	req.Body = postmanBody(asMap(rm["body"]), ctx)
	req.Auth = postmanAuth(rm["auth"], ctx, false)
	if hasScripts(item["event"]) {
		ctx.warn("Request scripts were not imported (Postman pm.* scripts are not compatible with Volley scripts).")
	}
	req.Normalize()
	return req
}

func postmanURL(v any) (string, []models.KeyValue) {
	if s, ok := v.(string); ok {
		return s, queryParams(s)
	}
	m := asMap(v)
	if m == nil {
		return "", nil
	}
	var params []models.KeyValue
	for _, q := range asSlice(m["query"]) {
		qm := asMap(q)
		if qm == nil || asString(qm["key"]) == "" {
			continue
		}
		params = append(params, models.KeyValue{
			Key: asString(qm["key"]), Value: asString(qm["value"]), Enabled: !asBool(qm["disabled"]),
		})
	}
	if raw := asString(m["raw"]); raw != "" {
		return raw, params
	}
	var b strings.Builder
	if p := asString(m["protocol"]); p != "" {
		b.WriteString(p + "://")
	}
	b.WriteString(joinParts(m["host"], "."))
	if port := asString(m["port"]); port != "" {
		b.WriteString(":" + port)
	}
	if p := joinParts(m["path"], "/"); p != "" {
		b.WriteString("/" + p)
	}
	return withQuery(b.String(), params), params
}

func joinParts(v any, sep string) string {
	if s, ok := v.(string); ok {
		return s
	}
	var parts []string
	for _, p := range asSlice(v) {
		parts = append(parts, asString(p))
	}
	return strings.Join(parts, sep)
}

func postmanBody(b map[string]any, ctx *postmanCtx) models.Body {
	if b == nil {
		return models.Body{Mode: models.BodyNone}
	}
	switch asString(b["mode"]) {
	case "raw":
		lang := ""
		if o := asMap(b["options"]); o != nil {
			if r := asMap(o["raw"]); r != nil {
				lang = asString(r["language"])
			}
		}
		raw := asString(b["raw"])
		mode := models.BodyText
		switch lang {
		case "json":
			mode = models.BodyJSON
		case "xml":
			mode = models.BodyXML
		case "html":
			mode = models.BodyHTML
		default:
			if json.Valid([]byte(strings.TrimSpace(raw))) && strings.HasPrefix(strings.TrimSpace(raw), "{") {
				mode = models.BodyJSON
			}
		}
		return models.Body{Mode: mode, Raw: raw}
	case "urlencoded":
		return models.Body{Mode: models.BodyURLEncoded, Form: postmanForm(b["urlencoded"])}
	case "formdata":
		return models.Body{Mode: models.BodyMultipart, Form: postmanForm(b["formdata"])}
	case "file":
		fm := asMap(b["file"])
		return models.Body{Mode: models.BodyBinary, FilePath: asString(fm["src"])}
	case "graphql":
		g := asMap(b["graphql"])
		return models.Body{Mode: models.BodyGraphQL, GraphQL: &models.GraphQLBody{
			Query: asString(g["query"]), Variables: asString(g["variables"]),
		}}
	}
	return models.Body{Mode: models.BodyNone}
}

func postmanForm(v any) []models.FormField {
	var out []models.FormField
	for _, f := range asSlice(v) {
		m := asMap(f)
		if m == nil || asString(m["key"]) == "" {
			continue
		}
		ff := models.FormField{Key: asString(m["key"]), Value: asString(m["value"]), Type: "text", Enabled: !asBool(m["disabled"])}
		if asString(m["type"]) == "file" {
			ff.Type = "file"
			ff.Value = asString(m["src"])
		}
		out = append(out, ff)
	}
	return out
}

func postmanVariables(v any) []models.KeyValue {
	out := []models.KeyValue{}
	for _, x := range asSlice(v) {
		m := asMap(x)
		if m == nil || asString(m["key"]) == "" {
			continue
		}
		out = append(out, models.KeyValue{Key: asString(m["key"]), Value: asString(m["value"]), Enabled: !asBool(m["disabled"])})
	}
	return out
}

// postmanAuth converts a Postman auth block. For requests a missing block
// means "inherit"; for collections and folders it also means inherit.
func postmanAuth(v any, ctx *postmanCtx, container bool) models.Auth {
	m := asMap(v)
	if m == nil {
		return models.Auth{Type: models.AuthInherit}
	}
	attr := func(kind, key string) string {
		for _, kv := range asSlice(m[kind]) {
			e := asMap(kv)
			if e != nil && asString(e["key"]) == key {
				return asString(e["value"])
			}
		}
		return ""
	}
	switch asString(m["type"]) {
	case "noauth":
		return models.Auth{Type: models.AuthNone}
	case "bearer":
		return models.Auth{Type: models.AuthBearer, Token: attr("bearer", "token")}
	case "basic":
		return models.Auth{Type: models.AuthBasic, Username: attr("basic", "username"), Password: attr("basic", "password")}
	case "apikey":
		in := attr("apikey", "in")
		if in != "query" {
			in = "header"
		}
		return models.Auth{Type: models.AuthAPIKey, KeyName: attr("apikey", "key"), KeyValue: attr("apikey", "value"), KeyIn: in}
	case "oauth2":
		grant := attr("oauth2", "grant_type")
		switch grant {
		case "client_credentials", "password", "authorization_code":
		case "authorization_code_with_pkce":
			grant = "authorization_code"
		default:
			grant = "authorization_code"
		}
		ctx.warn("OAuth 2.0 settings were imported on a best effort basis: check the token URL and credentials.")
		return models.Auth{Type: models.AuthOAuth2, OAuth2: &models.OAuth2{
			GrantType: grant, AuthURL: attr("oauth2", "authUrl"), TokenURL: attr("oauth2", "accessTokenUrl"),
			ClientID: attr("oauth2", "clientId"), ClientSecret: attr("oauth2", "clientSecret"),
			Scope: attr("oauth2", "scope"), AccessToken: attr("oauth2", "accessToken"),
		}}
	}
	ctx.warn(fmt.Sprintf("Auth type %q is not supported and was skipped.", asString(m["type"])))
	return models.Auth{Type: models.AuthInherit}
}

func hasScripts(v any) bool {
	for _, e := range asSlice(v) {
		m := asMap(e)
		if m == nil {
			continue
		}
		s := asMap(m["script"])
		if s == nil {
			continue
		}
		if ex := s["exec"]; ex != nil {
			if lines := asSlice(ex); len(lines) > 0 && strings.TrimSpace(joinParts(lines, "")) != "" {
				return true
			}
			if str, ok := ex.(string); ok && strings.TrimSpace(str) != "" {
				return true
			}
		}
	}
	return false
}

func descriptionText(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	if m := asMap(v); m != nil {
		return asString(m["content"])
	}
	return ""
}

func orDefault(s, def string) string {
	if strings.TrimSpace(s) == "" {
		return def
	}
	return s
}

func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}
