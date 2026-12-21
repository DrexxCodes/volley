package importers

import (
	"bytes"
	"encoding/json"
	"strings"

	"volley/backend/models"
)

// ExportPostman renders a bundle as a Postman Collection v2.1 JSON document.
func ExportPostman(b models.Bundle) ([]byte, error) {
	root := map[string]any{
		"info": map[string]any{
			"name":        b.Name,
			"description": b.Meta.Description,
			"schema":      "https://schema.getpostman.com/json/collection/v2.1.0/collection.json",
		},
		"item": postmanItemsOut(b),
	}
	if len(b.Meta.Variables) > 0 {
		var vars []map[string]any
		for _, v := range b.Meta.Variables {
			vars = append(vars, map[string]any{"key": v.Key, "value": v.Value, "disabled": !v.Enabled})
		}
		root["variable"] = vars
	}
	if a := authOut(b.Meta.Auth); a != nil {
		root["auth"] = a
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(root); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func postmanItemsOut(b models.Bundle) []any {
	items := []any{}
	for _, f := range b.Folders {
		folder := map[string]any{"name": f.Name, "item": postmanItemsOut(f)}
		if a := authOut(f.Meta.Auth); a != nil {
			folder["auth"] = a
		}
		items = append(items, folder)
	}
	for _, r := range b.Requests {
		items = append(items, map[string]any{"name": r.Name, "request": requestOut(r)})
	}
	return items
}

func requestOut(r models.Request) map[string]any {
	headers := []map[string]any{}
	for _, h := range r.Headers {
		if h.Key == "" {
			continue
		}
		headers = append(headers, map[string]any{"key": h.Key, "value": h.Value, "disabled": !h.Enabled})
	}
	u := map[string]any{"raw": r.URL}
	var query []map[string]any
	for _, p := range r.Params {
		query = append(query, map[string]any{"key": p.Key, "value": p.Value, "disabled": !p.Enabled})
	}
	if len(query) > 0 {
		u["query"] = query
	}
	out := map[string]any{"method": r.Method, "header": headers, "url": u}
	if r.Docs != "" {
		out["description"] = r.Docs
	}
	if body := bodyOut(r.Body); body != nil {
		out["body"] = body
	}
	if a := authOut(r.Auth); a != nil {
		out["auth"] = a
	}
	return out
}

func bodyOut(b models.Body) map[string]any {
	switch b.Mode {
	case models.BodyJSON, models.BodyText, models.BodyXML, models.BodyHTML:
		lang := map[string]string{models.BodyJSON: "json", models.BodyXML: "xml", models.BodyHTML: "html", models.BodyText: "text"}[b.Mode]
		return map[string]any{"mode": "raw", "raw": b.Raw, "options": map[string]any{"raw": map[string]any{"language": lang}}}
	case models.BodyURLEncoded:
		var rows []map[string]any
		for _, f := range b.Form {
			rows = append(rows, map[string]any{"key": f.Key, "value": f.Value, "disabled": !f.Enabled})
		}
		return map[string]any{"mode": "urlencoded", "urlencoded": rows}
	case models.BodyMultipart:
		var rows []map[string]any
		for _, f := range b.Form {
			row := map[string]any{"key": f.Key, "disabled": !f.Enabled}
			if f.Type == "file" {
				row["type"], row["src"] = "file", f.Value
			} else {
				row["type"], row["value"] = "text", f.Value
			}
			rows = append(rows, row)
		}
		return map[string]any{"mode": "formdata", "formdata": rows}
	case models.BodyGraphQL:
		g := b.GraphQL
		if g == nil {
			g = &models.GraphQLBody{}
		}
		return map[string]any{"mode": "graphql", "graphql": map[string]any{"query": g.Query, "variables": g.Variables}}
	case models.BodyBinary:
		return map[string]any{"mode": "file", "file": map[string]any{"src": b.FilePath}}
	}
	return nil
}

func authOut(a models.Auth) map[string]any {
	attrs := func(kv ...string) []map[string]any {
		var out []map[string]any
		for i := 0; i+1 < len(kv); i += 2 {
			out = append(out, map[string]any{"key": kv[i], "value": kv[i+1], "type": "string"})
		}
		return out
	}
	switch a.Type {
	case models.AuthNone:
		return map[string]any{"type": "noauth"}
	case models.AuthBearer:
		return map[string]any{"type": "bearer", "bearer": attrs("token", a.Token)}
	case models.AuthBasic:
		return map[string]any{"type": "basic", "basic": attrs("username", a.Username, "password", a.Password)}
	case models.AuthAPIKey:
		in := a.KeyIn
		if in == "" {
			in = "header"
		}
		return map[string]any{"type": "apikey", "apikey": attrs("key", a.KeyName, "value", a.KeyValue, "in", strings.ToLower(in))}
	}
	return nil
}
