package executor

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"mime/multipart"
	"net/textproto"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"volley/backend/interpolate"
	"volley/backend/models"
)

// builtBody is a request body ready to send.
type builtBody struct {
	data        []byte
	contentType string
	form        []models.FormField // resolved multipart fields (for snippets)
}

func isRawMode(mode string) bool {
	switch mode {
	case models.BodyJSON, models.BodyText, models.BodyXML, models.BodyHTML:
		return true
	}
	return false
}

func rawContentType(mode string) string {
	switch mode {
	case models.BodyJSON:
		return "application/json"
	case models.BodyXML:
		return "application/xml"
	case models.BodyHTML:
		return "text/html"
	}
	return "text/plain"
}

func buildBody(b models.Body, r *interpolate.Resolver) (builtBody, error) {
	switch {
	case b.Mode == models.BodyNone || b.Mode == "":
		return builtBody{}, nil
	case isRawMode(b.Mode):
		return builtBody{data: []byte(r.Expand(b.Raw)), contentType: rawContentType(b.Mode)}, nil
	case b.Mode == models.BodyURLEncoded:
		var parts []string
		for _, f := range b.Form {
			if !f.Enabled || f.Key == "" {
				continue
			}
			parts = append(parts, url.QueryEscape(r.Expand(f.Key))+"="+url.QueryEscape(r.Expand(f.Value)))
		}
		return builtBody{data: []byte(strings.Join(parts, "&")), contentType: "application/x-www-form-urlencoded"}, nil
	case b.Mode == models.BodyMultipart:
		return buildMultipart(b, r)
	case b.Mode == models.BodyBinary:
		path := r.Expand(b.FilePath)
		if path == "" {
			return builtBody{}, errors.New("binary body: choose a file")
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return builtBody{}, fmt.Errorf("binary body: cannot read file: %w", err)
		}
		return builtBody{data: data, contentType: "application/octet-stream"}, nil
	case b.Mode == models.BodyGraphQL:
		return buildGraphQL(b, r)
	}
	return builtBody{}, fmt.Errorf("unknown body mode %q", b.Mode)
}

func buildMultipart(b models.Body, r *interpolate.Resolver) (builtBody, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	var resolved []models.FormField
	for _, f := range b.Form {
		if !f.Enabled || f.Key == "" {
			continue
		}
		key, val := r.Expand(f.Key), r.Expand(f.Value)
		resolved = append(resolved, models.FormField{Key: key, Value: val, Type: f.Type, Enabled: true})
		if f.Type != "file" {
			if err := w.WriteField(key, val); err != nil {
				return builtBody{}, err
			}
			continue
		}
		data, err := os.ReadFile(val)
		if err != nil {
			return builtBody{}, fmt.Errorf("multipart field %q: cannot read file: %w", key, err)
		}
		ct := mime.TypeByExtension(strings.ToLower(filepath.Ext(val)))
		if ct == "" {
			ct = "application/octet-stream"
		}
		h := make(textproto.MIMEHeader)
		h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="%s"; filename="%s"`,
			escapeQuotes(key), escapeQuotes(filepath.Base(val))))
		h.Set("Content-Type", ct)
		part, err := w.CreatePart(h)
		if err != nil {
			return builtBody{}, err
		}
		if _, err := part.Write(data); err != nil {
			return builtBody{}, err
		}
	}
	if err := w.Close(); err != nil {
		return builtBody{}, err
	}
	return builtBody{data: buf.Bytes(), contentType: w.FormDataContentType(), form: resolved}, nil
}

var quoteEscaper = strings.NewReplacer(`\`, `\\`, `"`, `\"`)

func escapeQuotes(s string) string { return quoteEscaper.Replace(s) }

func buildGraphQL(b models.Body, r *interpolate.Resolver) (builtBody, error) {
	gq := b.GraphQL
	if gq == nil {
		gq = &models.GraphQLBody{}
	}
	payload := map[string]any{"query": r.Expand(gq.Query)}
	if vars := strings.TrimSpace(r.Expand(gq.Variables)); vars != "" {
		var v any
		if err := json.Unmarshal([]byte(vars), &v); err != nil {
			return builtBody{}, errors.New("GraphQL variables are not valid JSON: " + err.Error())
		}
		payload["variables"] = v
	}
	if op := strings.TrimSpace(r.Expand(gq.OperationName)); op != "" {
		payload["operationName"] = op
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return builtBody{}, err
	}
	return builtBody{data: data, contentType: "application/json"}, nil
}
