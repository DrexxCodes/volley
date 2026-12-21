package importers

import (
	"encoding/json"
	"errors"
	"regexp"
	"sort"
	"strings"

	"volley/backend/models"
)

var (
	insomniaVar = regexp.MustCompile(`\{\{\s*_\.([\w.\-]+)\s*\}\}`)
	insomniaTag = regexp.MustCompile(`\{%.*?%\}`)
)

func parseInsomnia(text string) (*Result, error) {
	var root map[string]any
	if err := json.Unmarshal([]byte(text), &root); err != nil {
		return nil, errors.New("invalid Insomnia JSON: " + err.Error())
	}
	resources := asSlice(root["resources"])
	if len(resources) == 0 {
		return nil, errors.New("this Insomnia export has no resources (only v4 JSON exports are supported)")
	}
	res := &Result{Format: FormatInsomnia}
	warned := false
	conv := func(s string) string {
		if insomniaTag.MatchString(s) {
			warned = true
		}
		return insomniaVar.ReplaceAllString(s, "{{$1}}")
	}

	type item struct {
		m    map[string]any
		sort float64
	}
	var items []item
	for _, r := range resources {
		m := asMap(r)
		if m == nil {
			continue
		}
		sk, _ := m["metaSortKey"].(float64)
		items = append(items, item{m, sk})
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].sort < items[j].sort })

	// Pass 1: containers.
	bundles := map[string]*models.Bundle{}
	parentOf := map[string]string{}
	var workspaces []string
	for _, it := range items {
		id, typ := asString(it.m["_id"]), asString(it.m["_type"])
		switch typ {
		case "workspace":
			b := newBundle(orDefault(asString(it.m["name"]), "Imported workspace"))
			b.Meta.Description = asString(it.m["description"])
			bundles[id] = &b
			workspaces = append(workspaces, id)
		case "request_group":
			b := newBundle(orDefault(asString(it.m["name"]), "Folder"))
			b.Meta.Description = asString(it.m["description"])
			bundles[id] = &b
			parentOf[id] = asString(it.m["parentId"])
		}
	}
	if len(workspaces) == 0 {
		b := newBundle("Imported collection")
		bundles["_root"] = &b
		workspaces = append(workspaces, "_root")
	}
	home := func(parent string) *models.Bundle {
		if b, ok := bundles[parent]; ok {
			return b
		}
		return bundles[workspaces[0]]
	}

	// Pass 2: requests.
	for _, it := range items {
		if asString(it.m["_type"]) != "request" {
			continue
		}
		req := insomniaRequest(it.m, conv)
		b := home(asString(it.m["parentId"]))
		b.Requests = append(b.Requests, req)
	}

	// Pass 3: attach folders to parents, deepest first is not required
	// because bundles are held by pointer and copied once at the end.
	var attach func(id string) models.Bundle
	attach = func(id string) models.Bundle {
		b := *bundles[id]
		var kids []string
		for cid, pid := range parentOf {
			if pid == id {
				kids = append(kids, cid)
			}
		}
		// keep export order
		order := map[string]int{}
		for i, it := range items {
			order[asString(it.m["_id"])] = i
		}
		sort.Slice(kids, func(i, j int) bool { return order[kids[i]] < order[kids[j]] })
		for _, k := range kids {
			b.Folders = append(b.Folders, attach(k))
		}
		return b
	}
	for _, w := range workspaces {
		res.Bundles = append(res.Bundles, attach(w))
	}

	res.Environments = insomniaEnvironments(items2maps(items, func(i item) map[string]any { return i.m }), bundles, workspaces)
	if warned {
		res.Warnings = append(res.Warnings, "Insomnia template tags ({% ... %}) are not supported and were left as plain text.")
	}
	return res, nil
}

func items2maps[T any](in []T, f func(T) map[string]any) []map[string]any {
	out := make([]map[string]any, 0, len(in))
	for _, v := range in {
		out = append(out, f(v))
	}
	return out
}

func insomniaRequest(m map[string]any, conv func(string) string) models.Request {
	var params []models.KeyValue
	for _, p := range asSlice(m["parameters"]) {
		pm := asMap(p)
		if pm == nil || asString(pm["name"]) == "" {
			continue
		}
		params = append(params, models.KeyValue{
			Key: conv(asString(pm["name"])), Value: conv(asString(pm["value"])), Enabled: !asBool(pm["disabled"]),
		})
	}
	rawURL := conv(asString(m["url"]))
	if len(params) > 0 && !strings.Contains(rawURL, "?") {
		rawURL = withQuery(rawURL, params)
	}
	req := newRequest(orDefault(asString(m["name"]), "Request"), orDefault(asString(m["method"]), "GET"), rawURL)
	if len(params) > 0 {
		req.Params = params
	}
	req.Docs = asString(m["description"])
	for _, h := range asSlice(m["headers"]) {
		hm := asMap(h)
		if hm == nil || asString(hm["name"]) == "" {
			continue
		}
		req.Headers = append(req.Headers, models.KeyValue{
			Key: conv(asString(hm["name"])), Value: conv(asString(hm["value"])), Enabled: !asBool(hm["disabled"]),
		})
	}
	req.Body = insomniaBody(asMap(m["body"]), conv)
	req.Auth = insomniaAuth(asMap(m["authentication"]), conv)
	req.Normalize()
	return req
}

func insomniaBody(b map[string]any, conv func(string) string) models.Body {
	if b == nil {
		return models.Body{Mode: models.BodyNone}
	}
	mime := strings.ToLower(asString(b["mimeType"]))
	text := conv(asString(b["text"]))
	form := func(file bool) []models.FormField {
		var out []models.FormField
		for _, p := range asSlice(b["params"]) {
			pm := asMap(p)
			if pm == nil || asString(pm["name"]) == "" {
				continue
			}
			f := models.FormField{Key: conv(asString(pm["name"])), Value: conv(asString(pm["value"])), Type: "text", Enabled: !asBool(pm["disabled"])}
			if file && asString(pm["type"]) == "file" {
				f.Type, f.Value = "file", asString(pm["fileName"])
			}
			out = append(out, f)
		}
		return out
	}
	switch {
	case mime == "" && text == "":
		return models.Body{Mode: models.BodyNone}
	case strings.Contains(mime, "x-www-form-urlencoded"):
		return models.Body{Mode: models.BodyURLEncoded, Form: form(false)}
	case strings.Contains(mime, "multipart"):
		return models.Body{Mode: models.BodyMultipart, Form: form(true)}
	case strings.Contains(mime, "graphql"):
		var g struct {
			Query     string `json:"query"`
			Variables any    `json:"variables"`
		}
		_ = json.Unmarshal([]byte(text), &g)
		vars := ""
		if g.Variables != nil {
			if vb, err := json.MarshalIndent(g.Variables, "", "  "); err == nil {
				vars = string(vb)
			}
		}
		return models.Body{Mode: models.BodyGraphQL, GraphQL: &models.GraphQLBody{Query: g.Query, Variables: vars}}
	case strings.Contains(mime, "json"):
		return models.Body{Mode: models.BodyJSON, Raw: text}
	case strings.Contains(mime, "xml"):
		return models.Body{Mode: models.BodyXML, Raw: text}
	case strings.Contains(mime, "html"):
		return models.Body{Mode: models.BodyHTML, Raw: text}
	case text != "":
		return models.Body{Mode: models.BodyText, Raw: text}
	}
	return models.Body{Mode: models.BodyNone}
}

func insomniaAuth(a map[string]any, conv func(string) string) models.Auth {
	if len(a) == 0 {
		return models.Auth{Type: models.AuthInherit}
	}
	if asBool(a["disabled"]) {
		return models.Auth{Type: models.AuthNone}
	}
	switch asString(a["type"]) {
	case "bearer":
		return models.Auth{Type: models.AuthBearer, Token: conv(asString(a["token"]))}
	case "basic":
		return models.Auth{Type: models.AuthBasic, Username: conv(asString(a["username"])), Password: conv(asString(a["password"]))}
	case "apikey":
		in := "header"
		if asString(a["addTo"]) == "queryParams" {
			in = "query"
		}
		return models.Auth{Type: models.AuthAPIKey, KeyName: conv(asString(a["key"])), KeyValue: conv(asString(a["value"])), KeyIn: in}
	case "oauth2":
		grant := asString(a["grantType"])
		if grant != "client_credentials" && grant != "password" {
			grant = "authorization_code"
		}
		return models.Auth{Type: models.AuthOAuth2, OAuth2: &models.OAuth2{
			GrantType: grant, AuthURL: conv(asString(a["authorizationUrl"])), TokenURL: conv(asString(a["accessTokenUrl"])),
			ClientID: conv(asString(a["clientId"])), ClientSecret: conv(asString(a["clientSecret"])),
			Scope: conv(asString(a["scope"])), Username: conv(asString(a["username"])), Password: conv(asString(a["password"])),
		}}
	}
	return models.Auth{Type: models.AuthInherit}
}

// insomniaEnvironments turns base and sub environments into Volley
// environments. Sub environments inherit the base variables.
func insomniaEnvironments(items []map[string]any, bundles map[string]*models.Bundle, workspaces []string) []models.Environment {
	type env struct {
		id, parent, name string
		vars             []models.KeyValue
	}
	var all []env
	for _, m := range items {
		if asString(m["_type"]) != "environment" {
			continue
		}
		all = append(all, env{
			id: asString(m["_id"]), parent: asString(m["parentId"]),
			name: asString(m["name"]), vars: flattenEnv(asMap(m["data"]), ""),
		})
	}
	isWorkspace := map[string]bool{}
	for _, w := range workspaces {
		isWorkspace[w] = true
	}
	var out []models.Environment
	for _, base := range all {
		if !isWorkspace[base.parent] {
			continue
		}
		wsName := ""
		if b := bundles[base.parent]; b != nil {
			wsName = b.Name
		}
		hasSub := false
		for _, sub := range all {
			if sub.parent != base.id {
				continue
			}
			hasSub = true
			merged := mergeVars(base.vars, sub.vars)
			out = append(out, models.Environment{Name: strings.TrimSpace(wsName + " " + orDefault(sub.name, "Environment")), Variables: merged})
		}
		if !hasSub && len(base.vars) > 0 {
			out = append(out, models.Environment{Name: strings.TrimSpace(wsName + " (base)"), Variables: base.vars})
		}
	}
	return out
}

func mergeVars(base, over []models.KeyValue) []models.KeyValue {
	idx := map[string]int{}
	out := append([]models.KeyValue{}, base...)
	for i, v := range out {
		idx[v.Key] = i
	}
	for _, v := range over {
		if i, ok := idx[v.Key]; ok {
			out[i] = v
		} else {
			out = append(out, v)
		}
	}
	return out
}

func flattenEnv(m map[string]any, prefix string) []models.KeyValue {
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := []models.KeyValue{}
	for _, k := range keys {
		name := prefix + k
		switch t := m[k].(type) {
		case map[string]any:
			out = append(out, flattenEnv(t, name+".")...)
		case string:
			out = append(out, models.KeyValue{Key: name, Value: insomniaVar.ReplaceAllString(t, "{{$1}}"), Enabled: true})
		case nil:
		default:
			if s := asString(t); s != "" {
				out = append(out, models.KeyValue{Key: name, Value: s, Enabled: true})
			} else if b, err := json.Marshal(t); err == nil {
				out = append(out, models.KeyValue{Key: name, Value: string(b), Enabled: true})
			}
		}
	}
	return out
}
