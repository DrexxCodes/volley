package importers

import (
	"encoding/json"
	"errors"
	"sort"
	"strings"

	"volley/backend/models"
)

var openAPIMethods = []string{"get", "post", "put", "patch", "delete", "head", "options"}

type oaCtx struct {
	root map[string]any
}

func parseOpenAPI(text string) (*Result, error) {
	data := []byte(text)
	if t := strings.TrimSpace(text); !strings.HasPrefix(t, "{") {
		if YAMLToJSON == nil {
			return nil, errors.New("YAML OpenAPI documents need the YAML converter, which is not available in this build: convert the file to JSON and import that")
		}
		conv, err := YAMLToJSON(data)
		if err != nil {
			return nil, errors.New("invalid YAML: " + err.Error())
		}
		data = conv
	}
	var root map[string]any
	if err := json.Unmarshal(data, &root); err != nil {
		return nil, errors.New("invalid OpenAPI document: " + err.Error())
	}
	if root["openapi"] == nil && root["swagger"] == nil {
		return nil, errors.New("this does not look like an OpenAPI or Swagger document")
	}
	c := &oaCtx{root: root}
	info := asMap(root["info"])
	b := newBundle(orDefault(asString(info["title"]), "Imported API"))
	b.Meta.Description = asString(info["description"])
	base := c.baseURL()
	b.Meta.Variables = []models.KeyValue{{Key: "baseUrl", Value: base, Enabled: true}}
	pathVars := map[string]string{}
	c.applySecurity(&b)

	paths := asMap(root["paths"])
	var pathKeys []string
	for p := range paths {
		pathKeys = append(pathKeys, p)
	}
	sort.Strings(pathKeys)
	folders := map[string]*models.Bundle{}
	var folderOrder []string
	for _, p := range pathKeys {
		item := asMap(paths[p])
		for _, method := range openAPIMethods {
			op := asMap(item[method])
			if op == nil {
				continue
			}
			req := c.request(method, p, item, op, pathVars)
			tag := "default"
			if tags := asSlice(op["tags"]); len(tags) > 0 && asString(tags[0]) != "" {
				tag = asString(tags[0])
			}
			f := folders[tag]
			if f == nil {
				nb := newBundle(tag)
				folders[tag] = &nb
				folderOrder = append(folderOrder, tag)
				f = &nb
			}
			f.Requests = append(f.Requests, req)
		}
	}
	for _, t := range folderOrder {
		b.Folders = append(b.Folders, *folders[t])
	}
	var names []string
	for n := range pathVars {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if !hasVar(b.Meta.Variables, n) {
			b.Meta.Variables = append(b.Meta.Variables, models.KeyValue{Key: n, Value: pathVars[n], Enabled: true})
		}
	}
	return &Result{Format: FormatOpenAPI, Bundles: []models.Bundle{b}}, nil
}

func hasVar(vs []models.KeyValue, k string) bool {
	for _, v := range vs {
		if v.Key == k {
			return true
		}
	}
	return false
}

func (c *oaCtx) baseURL() string {
	if servers := asSlice(c.root["servers"]); len(servers) > 0 {
		u := asString(asMap(servers[0])["url"])
		if vars := asMap(asMap(servers[0])["variables"]); vars != nil {
			for k, v := range vars {
				u = strings.ReplaceAll(u, "{"+k+"}", asString(asMap(v)["default"]))
			}
		}
		return strings.TrimRight(u, "/")
	}
	host := asString(c.root["host"])
	if host == "" {
		return "http://localhost"
	}
	scheme := "https"
	if s := asSlice(c.root["schemes"]); len(s) > 0 {
		scheme = asString(s[0])
	}
	return scheme + "://" + host + strings.TrimRight(asString(c.root["basePath"]), "/")
}

// applySecurity maps the first usable security scheme onto the collection.
func (c *oaCtx) applySecurity(b *models.Bundle) {
	schemes := asMap(asMap(c.root["components"])["securitySchemes"])
	if schemes == nil {
		schemes = asMap(c.root["securityDefinitions"])
	}
	var names []string
	for n := range schemes {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		s := asMap(schemes[n])
		switch strings.ToLower(asString(s["type"])) {
		case "http":
			switch strings.ToLower(asString(s["scheme"])) {
			case "bearer":
				b.Meta.Auth = models.Auth{Type: models.AuthBearer, Token: "{{token}}"}
				b.Meta.Variables = append(b.Meta.Variables, models.KeyValue{Key: "token", Value: "", Enabled: true})
				return
			case "basic":
				b.Meta.Auth = models.Auth{Type: models.AuthBasic, Username: "{{username}}", Password: "{{password}}"}
				b.Meta.Variables = append(b.Meta.Variables,
					models.KeyValue{Key: "username", Value: "", Enabled: true},
					models.KeyValue{Key: "password", Value: "", Enabled: true})
				return
			}
		case "apikey":
			in := "header"
			if asString(s["in"]) == "query" {
				in = "query"
			}
			b.Meta.Auth = models.Auth{Type: models.AuthAPIKey, KeyName: asString(s["name"]), KeyValue: "{{apiKey}}", KeyIn: in}
			b.Meta.Variables = append(b.Meta.Variables, models.KeyValue{Key: "apiKey", Value: "", Enabled: true})
			return
		case "basic":
			b.Meta.Auth = models.Auth{Type: models.AuthBasic, Username: "{{username}}", Password: "{{password}}"}
			return
		}
	}
}

func (c *oaCtx) request(method, path string, item, op map[string]any, pathVars map[string]string) models.Request {
	name := orDefault(asString(op["summary"]), orDefault(asString(op["operationId"]), strings.ToUpper(method)+" "+path))
	// {id} becomes the variable {{id}}.
	urlPath := path
	var vars []string
	for {
		i := strings.IndexByte(urlPath, '{')
		j := strings.IndexByte(urlPath, '}')
		if i < 0 || j < i {
			break
		}
		v := urlPath[i+1 : j]
		vars = append(vars, v)
		urlPath = urlPath[:i] + "\x00" + v + "\x01" + urlPath[j+1:]
	}
	urlPath = strings.NewReplacer("\x00", "{{", "\x01", "}}").Replace(urlPath)
	req := newRequest(name, method, "{{baseUrl}}"+urlPath)
	req.Docs = orDefault(asString(op["description"]), asString(op["summary"]))
	for _, v := range vars {
		if _, ok := pathVars[v]; !ok {
			pathVars[v] = "1"
		}
	}

	var query []models.KeyValue
	params := append(asSlice(item["parameters"]), asSlice(op["parameters"])...)
	var bodySchema map[string]any
	for _, p := range params {
		pm := c.resolve(asMap(p))
		if pm == nil {
			continue
		}
		pname := asString(pm["name"])
		required := asBool(pm["required"])
		val := ""
		if ex := pm["example"]; ex != nil {
			val = asString(ex)
		} else if schema := c.resolve(asMap(pm["schema"])); schema != nil {
			val = scalarString(c.example(schema, 0))
		} else if d := pm["default"]; d != nil {
			val = asString(d)
		}
		switch asString(pm["in"]) {
		case "query":
			query = append(query, models.KeyValue{Key: pname, Value: val, Enabled: required, Description: asString(pm["description"])})
		case "header":
			req.Headers = append(req.Headers, models.KeyValue{Key: pname, Value: val, Enabled: required, Description: asString(pm["description"])})
		case "body":
			bodySchema = c.resolve(asMap(pm["schema"]))
		}
	}
	if len(query) > 0 {
		req.Params = query
		req.URL = withQuery(req.URL, enabledOnly(query))
	}

	if rb := c.resolve(asMap(op["requestBody"])); rb != nil {
		content := asMap(rb["content"])
		if jm := pickJSON(content); jm != nil {
			ex := jm["example"]
			if ex == nil {
				if schema := c.resolve(asMap(jm["schema"])); schema != nil {
					ex = c.example(schema, 0)
				}
			}
			req.Body = jsonBody(ex)
		} else if form := asMap(content["application/x-www-form-urlencoded"]); form != nil {
			req.Body = models.Body{Mode: models.BodyURLEncoded, Form: c.formFields(form, false)}
		} else if form := asMap(content["multipart/form-data"]); form != nil {
			req.Body = models.Body{Mode: models.BodyMultipart, Form: c.formFields(form, true)}
		}
	} else if bodySchema != nil {
		req.Body = jsonBody(c.example(bodySchema, 0))
	}
	req.Normalize()
	return req
}

func enabledOnly(in []models.KeyValue) []models.KeyValue {
	var out []models.KeyValue
	for _, kv := range in {
		if kv.Enabled {
			out = append(out, kv)
		}
	}
	return out
}

func pickJSON(content map[string]any) map[string]any {
	for _, k := range []string{"application/json", "application/*+json", "text/json"} {
		if m := asMap(content[k]); m != nil {
			return m
		}
	}
	for k, v := range content {
		if strings.Contains(k, "json") {
			return asMap(v)
		}
	}
	return nil
}

func jsonBody(example any) models.Body {
	if example == nil {
		return models.Body{Mode: models.BodyJSON, Raw: "{}"}
	}
	b, err := json.MarshalIndent(example, "", "  ")
	if err != nil {
		return models.Body{Mode: models.BodyJSON, Raw: "{}"}
	}
	return models.Body{Mode: models.BodyJSON, Raw: string(b)}
}

func (c *oaCtx) formFields(media map[string]any, multipart bool) []models.FormField {
	schema := c.resolve(asMap(media["schema"]))
	props := asMap(schema["properties"])
	var names []string
	for n := range props {
		names = append(names, n)
	}
	sort.Strings(names)
	var out []models.FormField
	for _, n := range names {
		ps := c.resolve(asMap(props[n]))
		f := models.FormField{Key: n, Type: "text", Enabled: true}
		if multipart && asString(ps["format"]) == "binary" {
			f.Type = "file"
		} else {
			f.Value = scalarString(c.example(ps, 1))
		}
		out = append(out, f)
	}
	return out
}

// resolve follows a local $ref.
func (c *oaCtx) resolve(m map[string]any) map[string]any {
	for i := 0; i < 10 && m != nil; i++ {
		ref := asString(m["$ref"])
		if ref == "" || !strings.HasPrefix(ref, "#/") {
			return m
		}
		var cur any = c.root
		for _, part := range strings.Split(ref[2:], "/") {
			part = strings.NewReplacer("~1", "/", "~0", "~").Replace(part)
			cm := asMap(cur)
			if cm == nil {
				return nil
			}
			cur = cm[part]
		}
		m = asMap(cur)
	}
	return m
}

// example builds a sample value for a schema.
func (c *oaCtx) example(s map[string]any, depth int) any {
	s = c.resolve(s)
	if s == nil || depth > 6 {
		return nil
	}
	if ex, ok := s["example"]; ok {
		return ex
	}
	if d, ok := s["default"]; ok {
		return d
	}
	if en := asSlice(s["enum"]); len(en) > 0 {
		return en[0]
	}
	for _, key := range []string{"allOf", "oneOf", "anyOf"} {
		if parts := asSlice(s[key]); len(parts) > 0 {
			if key == "allOf" {
				merged := map[string]any{}
				for _, p := range parts {
					if m, ok := c.example(asMap(p), depth+1).(map[string]any); ok {
						for k, v := range m {
							merged[k] = v
						}
					}
				}
				return merged
			}
			return c.example(asMap(parts[0]), depth+1)
		}
	}
	typ := asString(s["type"])
	if typ == "" && s["properties"] != nil {
		typ = "object"
	}
	switch typ {
	case "object":
		out := map[string]any{}
		props := asMap(s["properties"])
		var names []string
		for n := range props {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			out[n] = c.example(asMap(props[n]), depth+1)
		}
		return out
	case "array":
		if item := c.example(asMap(s["items"]), depth+1); item != nil {
			return []any{item}
		}
		return []any{}
	case "integer":
		return 0
	case "number":
		return 0.0
	case "boolean":
		return false
	case "string":
		switch asString(s["format"]) {
		case "date-time":
			return "2024-01-01T00:00:00Z"
		case "date":
			return "2024-01-01"
		case "email":
			return "user@example.com"
		case "uuid":
			return "00000000-0000-0000-0000-000000000000"
		case "uri", "url":
			return "https://example.com"
		}
		return "string"
	}
	return nil
}

func scalarString(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case map[string]any, []any:
		b, _ := json.Marshal(t)
		return string(b)
	}
	return asString(v)
}
