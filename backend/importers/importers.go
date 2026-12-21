// Package importers converts other tools' formats into Volley bundles:
// cURL commands, Postman collections and environments, Insomnia v4 exports,
// OpenAPI 3 and Swagger 2 documents, and Volley's own export format. It also
// exports a bundle as a Postman v2.1 collection.
package importers

import (
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
	"strings"

	"volley/backend/models"
)

// Format ids.
const (
	FormatCurl     = "curl"
	FormatPostman  = "postman"
	FormatInsomnia = "insomnia"
	FormatOpenAPI  = "openapi"
	FormatVolley   = "volley"
)

// YAMLToJSON converts YAML to JSON. It is nil until the application wires a
// YAML library in, in which case YAML OpenAPI documents are rejected with a
// clear message.
var YAMLToJSON func(data []byte) ([]byte, error)

// Result is the parsed content of an import.
type Result struct {
	Format       string
	Bundles      []models.Bundle
	Environments []models.Environment
	Warnings     []string
}

// Detect guesses the format of text. It returns "" when it cannot tell.
func Detect(text string) string {
	t := strings.TrimSpace(text)
	if t == "" {
		return ""
	}
	if strings.HasPrefix(strings.ToLower(t), "curl ") || strings.HasPrefix(strings.ToLower(t), "curl\t") {
		return FormatCurl
	}
	var m map[string]any
	if strings.HasPrefix(t, "{") && json.Unmarshal([]byte(t), &m) == nil {
		switch {
		case m["format"] == "volley-collection":
			return FormatVolley
		case m["_type"] == "export" || m["__export_format"] != nil:
			return FormatInsomnia
		case m["openapi"] != nil || m["swagger"] != nil:
			return FormatOpenAPI
		case m["info"] != nil && m["item"] != nil:
			return FormatPostman
		case m["values"] != nil && m["name"] != nil:
			return FormatPostman
		}
		return ""
	}
	for _, line := range strings.Split(t, "\n") {
		l := strings.TrimSpace(line)
		if strings.HasPrefix(l, "openapi:") || strings.HasPrefix(l, "swagger:") {
			return FormatOpenAPI
		}
	}
	return ""
}

// Parse converts text of the given format (or "auto") into a Result.
func Parse(format, text string) (*Result, error) {
	if format == "" || format == "auto" {
		format = Detect(text)
		if format == "" {
			return nil, errors.New("could not recognise this format: expected a cURL command, a Postman collection or environment, an Insomnia export, an OpenAPI or Swagger document, or a Volley export")
		}
	}
	switch format {
	case FormatCurl:
		req, err := ParseCurl(text)
		if err != nil {
			return nil, err
		}
		b := models.Bundle{Name: "Imported from cURL", Requests: []models.Request{req}, Folders: []models.Bundle{}}
		b.Meta.Normalize()
		return &Result{Format: format, Bundles: []models.Bundle{b}}, nil
	case FormatPostman:
		return parsePostman(text)
	case FormatInsomnia:
		return parseInsomnia(text)
	case FormatOpenAPI:
		return parseOpenAPI(text)
	case FormatVolley:
		var b models.Bundle
		if err := json.Unmarshal([]byte(text), &b); err != nil {
			return nil, errors.New("invalid Volley export: " + err.Error())
		}
		normalizeBundle(&b)
		return &Result{Format: format, Bundles: []models.Bundle{b}, Environments: b.Environments}, nil
	}
	return nil, errors.New("unknown import format: " + format)
}

func normalizeBundle(b *models.Bundle) {
	b.Meta.Normalize()
	if b.Requests == nil {
		b.Requests = []models.Request{}
	}
	if b.Folders == nil {
		b.Folders = []models.Bundle{}
	}
	for i := range b.Requests {
		b.Requests[i].Normalize()
	}
	for i := range b.Folders {
		normalizeBundle(&b.Folders[i])
	}
}

func newBundle(name string) models.Bundle {
	b := models.Bundle{Name: name, Requests: []models.Request{}, Folders: []models.Bundle{}}
	b.Meta.Name = name
	b.Meta.Normalize()
	return b
}

func newRequest(name, method, rawURL string) models.Request {
	r := models.Request{Name: name, Method: strings.ToUpper(method), URL: rawURL}
	r.Params = queryParams(rawURL)
	r.Normalize()
	return r
}

// queryParams mirrors the query string of rawURL as table rows.
func queryParams(rawURL string) []models.KeyValue {
	out := []models.KeyValue{}
	q := rawURL
	if i := strings.IndexByte(q, '#'); i >= 0 {
		q = q[:i]
	}
	i := strings.IndexByte(q, '?')
	if i < 0 || i == len(q)-1 {
		return out
	}
	for _, pair := range strings.Split(q[i+1:], "&") {
		if pair == "" {
			continue
		}
		k, v, _ := strings.Cut(pair, "=")
		out = append(out, models.KeyValue{Key: unescape(k), Value: unescape(v), Enabled: true})
	}
	return out
}

func unescape(s string) string {
	if strings.Contains(s, "{{") {
		return s
	}
	if u, err := url.QueryUnescape(s); err == nil {
		return u
	}
	return s
}

// withQuery appends enabled params to rawURL.
func withQuery(rawURL string, params []models.KeyValue) string {
	var parts []string
	for _, p := range params {
		if p.Enabled && p.Key != "" {
			parts = append(parts, url.QueryEscape(p.Key)+"="+url.QueryEscape(p.Value))
		}
	}
	if len(parts) == 0 {
		return rawURL
	}
	sep := "?"
	if strings.Contains(rawURL, "?") {
		sep = "&"
	}
	return rawURL + sep + strings.Join(parts, "&")
}

// Small tolerant accessors for decoded JSON.

func asMap(v any) map[string]any {
	m, _ := v.(map[string]any)
	return m
}

func asSlice(v any) []any {
	s, _ := v.([]any)
	return s
}

func asString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case bool:
		if t {
			return "true"
		}
		return "false"
	}
	return ""
}

func asBool(v any) bool {
	b, _ := v.(bool)
	return b
}
