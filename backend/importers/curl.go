package importers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"unicode"

	"volley/backend/models"
)

// ParseCurl converts a cURL command line (bash style quoting, as produced by
// browser dev tools) into a request.
func ParseCurl(text string) (models.Request, error) {
	tokens, err := splitShell(text)
	if err != nil {
		return models.Request{}, err
	}
	if len(tokens) > 0 && strings.EqualFold(tokens[0], "curl") {
		tokens = tokens[1:]
	}
	if len(tokens) == 0 {
		return models.Request{}, errors.New("empty cURL command")
	}
	st := &curlState{}
	if err := st.consume(tokens); err != nil {
		return models.Request{}, err
	}
	return st.build()
}

type curlState struct {
	method       string
	url          string
	headers      []models.KeyValue
	data         []string
	urlencoded   []string
	forms        []models.FormField
	user         string
	getMode      bool
	head         bool
	insecure     bool
	follow       bool
	jsonFlag     bool
	cookie       string
	userAgent    string
	referer      string
	maxTimeSec   float64
	noValueFlags map[byte]bool
}

// short flags that take a value.
const valueShort = "XHdDuFAbeumoTxcwKrz"

func (s *curlState) consume(tokens []string) error {
	for i := 0; i < len(tokens); i++ {
		t := tokens[i]
		next := func() (string, error) {
			if i+1 >= len(tokens) {
				return "", fmt.Errorf("option %s needs a value", t)
			}
			i++
			return tokens[i], nil
		}
		switch {
		case strings.HasPrefix(t, "--"):
			name, val, hasVal := strings.Cut(t[2:], "=")
			get := func() (string, error) {
				if hasVal {
					return val, nil
				}
				return next()
			}
			var v string
			var err error
			switch name {
			case "request":
				if v, err = get(); err == nil {
					s.method = strings.ToUpper(v)
				}
			case "header":
				if v, err = get(); err == nil {
					s.addHeader(v)
				}
			case "data", "data-raw", "data-binary", "data-ascii":
				if v, err = get(); err == nil {
					s.data = append(s.data, v)
				}
			case "data-urlencode":
				if v, err = get(); err == nil {
					s.urlencoded = append(s.urlencoded, v)
				}
			case "form", "form-string":
				if v, err = get(); err == nil {
					s.addForm(v)
				}
			case "user":
				if v, err = get(); err == nil {
					s.user = v
				}
			case "user-agent":
				if v, err = get(); err == nil {
					s.userAgent = v
				}
			case "referer":
				if v, err = get(); err == nil {
					s.referer = v
				}
			case "cookie":
				if v, err = get(); err == nil {
					s.cookie = v
				}
			case "url":
				if v, err = get(); err == nil {
					s.url = v
				}
			case "json":
				if v, err = get(); err == nil {
					s.data = append(s.data, v)
					s.jsonFlag = true
				}
			case "max-time":
				if v, err = get(); err == nil {
					s.maxTimeSec, _ = strconv.ParseFloat(v, 64)
				}
			case "get":
				s.getMode = true
			case "head":
				s.head = true
			case "insecure":
				s.insecure = true
			case "location", "location-trusted":
				s.follow = true
			case "compressed", "silent", "show-error", "verbose", "fail", "include", "globoff", "http1.1", "http2", "no-keepalive", "progress-bar", "location-trusted-off":
			default:
				// Unknown option: if it looks like it carries a value in the
				// next token we cannot know, so ignore only this token.
			}
			if err != nil {
				return err
			}
		case len(t) > 1 && t[0] == '-':
			if err := s.shortFlags(t, next); err != nil {
				return err
			}
		default:
			if s.url == "" {
				s.url = t
			}
		}
	}
	return nil
}

func (s *curlState) shortFlags(t string, next func() (string, error)) error {
	for j := 1; j < len(t); j++ {
		c := t[j]
		if strings.IndexByte(valueShort, c) >= 0 {
			val := t[j+1:]
			if val == "" {
				var err error
				if val, err = next(); err != nil {
					return err
				}
			}
			switch c {
			case 'X':
				s.method = strings.ToUpper(val)
			case 'H':
				s.addHeader(val)
			case 'd':
				s.data = append(s.data, val)
			case 'F':
				s.addForm(val)
			case 'u':
				s.user = val
			case 'A':
				s.userAgent = val
			case 'e':
				s.referer = val
			case 'b':
				s.cookie = val
			}
			return nil
		}
		switch c {
		case 'G':
			s.getMode = true
		case 'I':
			s.head = true
		case 'k':
			s.insecure = true
		case 'L':
			s.follow = true
		}
	}
	return nil
}

func (s *curlState) addHeader(h string) {
	k, v, ok := strings.Cut(h, ":")
	if !ok {
		return
	}
	s.headers = append(s.headers, models.KeyValue{Key: strings.TrimSpace(k), Value: strings.TrimSpace(v), Enabled: true})
}

func (s *curlState) addForm(v string) {
	k, val, ok := strings.Cut(v, "=")
	if !ok {
		return
	}
	f := models.FormField{Key: k, Type: "text", Enabled: true}
	if strings.HasPrefix(val, "@") {
		f.Type = "file"
		val = val[1:]
	}
	if i := strings.Index(val, ";type="); i >= 0 {
		val = val[:i]
	}
	f.Value = val
	s.forms = append(s.forms, f)
}

func (s *curlState) build() (models.Request, error) {
	if s.url == "" {
		return models.Request{}, errors.New("no URL found in the cURL command")
	}
	target := s.url
	if !strings.Contains(target, "://") && !strings.HasPrefix(target, "{{") {
		target = "http://" + target
	}
	if s.userAgent != "" {
		s.headers = append(s.headers, models.KeyValue{Key: "User-Agent", Value: s.userAgent, Enabled: true})
	}
	if s.referer != "" {
		s.headers = append(s.headers, models.KeyValue{Key: "Referer", Value: s.referer, Enabled: true})
	}
	if s.cookie != "" {
		s.headers = append(s.headers, models.KeyValue{Key: "Cookie", Value: s.cookie, Enabled: true})
	}
	if s.jsonFlag {
		if !headerPresent(s.headers, "Content-Type") {
			s.headers = append(s.headers, models.KeyValue{Key: "Content-Type", Value: "application/json", Enabled: true})
		}
		if !headerPresent(s.headers, "Accept") {
			s.headers = append(s.headers, models.KeyValue{Key: "Accept", Value: "application/json", Enabled: true})
		}
	}

	bodyText := strings.Join(s.data, "&")
	for _, u := range s.urlencoded {
		k, v, hasEq := strings.Cut(u, "=")
		enc := url.QueryEscape(v)
		if hasEq && k != "" {
			enc = url.QueryEscape(k) + "=" + enc
		}
		if bodyText != "" {
			bodyText += "&"
		}
		bodyText += enc
	}

	if s.getMode && bodyText != "" {
		sep := "?"
		if strings.Contains(target, "?") {
			sep = "&"
		}
		target += sep + bodyText
		bodyText = ""
	}

	method := s.method
	hasBody := bodyText != "" || len(s.forms) > 0
	switch {
	case method != "":
	case s.head:
		method = "HEAD"
	case hasBody:
		method = "POST"
	default:
		method = "GET"
	}

	req := newRequest(requestName(method, target), method, target)
	req.Headers = s.headers

	switch {
	case len(s.forms) > 0:
		req.Body = models.Body{Mode: models.BodyMultipart, Form: s.forms}
		req.Headers = dropHeader(req.Headers, "Content-Type")
	case bodyText != "":
		ct := headerValue(s.headers, "Content-Type")
		switch {
		case strings.Contains(strings.ToLower(ct), "x-www-form-urlencoded"):
			req.Body = models.Body{Mode: models.BodyURLEncoded, Form: formFromEncoded(bodyText)}
			req.Headers = dropHeader(req.Headers, "Content-Type")
		case strings.Contains(strings.ToLower(ct), "json") || (ct == "" && json.Valid([]byte(bodyText))):
			req.Body = models.Body{Mode: models.BodyJSON, Raw: bodyText}
		case strings.Contains(strings.ToLower(ct), "xml"):
			req.Body = models.Body{Mode: models.BodyXML, Raw: bodyText}
		default:
			req.Body = models.Body{Mode: models.BodyText, Raw: bodyText}
			if ct == "" {
				req.Headers = append(req.Headers, models.KeyValue{Key: "Content-Type", Value: "application/x-www-form-urlencoded", Enabled: true})
				req.Body = models.Body{Mode: models.BodyURLEncoded, Form: formFromEncoded(bodyText)}
				req.Headers = dropHeader(req.Headers, "Content-Type")
			}
		}
	}

	if s.user != "" {
		u, p, _ := strings.Cut(s.user, ":")
		req.Auth = models.Auth{Type: models.AuthBasic, Username: u, Password: p}
	}
	if s.insecure {
		f := false
		req.Settings.VerifyTLS = &f
	}
	if s.follow {
		t := true
		req.Settings.FollowRedirects = &t
	}
	if s.maxTimeSec > 0 {
		ms := int(s.maxTimeSec * 1000)
		req.Settings.TimeoutMs = &ms
	}
	req.Normalize()
	return req, nil
}

func formFromEncoded(s string) []models.FormField {
	var out []models.FormField
	for _, pair := range strings.Split(s, "&") {
		if pair == "" {
			continue
		}
		k, v, _ := strings.Cut(pair, "=")
		out = append(out, models.FormField{Key: unescape(k), Value: unescape(v), Type: "text", Enabled: true})
	}
	return out
}

func requestName(method, target string) string {
	u, err := url.Parse(target)
	if err != nil || u.Host == "" {
		return method + " " + target
	}
	p := u.Path
	if p == "" {
		p = "/"
	}
	return method + " " + u.Host + p
}

func headerPresent(hs []models.KeyValue, name string) bool { return headerValue(hs, name) != "" }

func headerValue(hs []models.KeyValue, name string) string {
	for _, h := range hs {
		if strings.EqualFold(h.Key, name) {
			return h.Value
		}
	}
	return ""
}

func dropHeader(hs []models.KeyValue, name string) []models.KeyValue {
	out := hs[:0:0]
	for _, h := range hs {
		if !strings.EqualFold(h.Key, name) {
			out = append(out, h)
		}
	}
	return out
}

// splitShell splits a command line like a POSIX shell: single quotes, double
// quotes, backslash escapes, $'...' strings and backslash-newline joins.
func splitShell(s string) ([]string, error) {
	s = strings.ReplaceAll(s, "\\\r\n", " ")
	s = strings.ReplaceAll(s, "\\\n", " ")
	r := []rune(s)
	var tokens []string
	var cur strings.Builder
	inTok := false
	for i := 0; i < len(r); i++ {
		c := r[i]
		switch {
		case c == '\'':
			inTok = true
			j := i + 1
			for j < len(r) && r[j] != '\'' {
				cur.WriteRune(r[j])
				j++
			}
			if j >= len(r) {
				return nil, errors.New("unterminated single quote in the cURL command")
			}
			i = j
		case c == '$' && i+1 < len(r) && r[i+1] == '\'':
			inTok = true
			j := i + 2
			for j < len(r) && r[j] != '\'' {
				if r[j] == '\\' && j+1 < len(r) {
					consumed := ansiEscape(r, j, &cur)
					j += consumed
					continue
				}
				cur.WriteRune(r[j])
				j++
			}
			if j >= len(r) {
				return nil, errors.New("unterminated $'...' string in the cURL command")
			}
			i = j
		case c == '"':
			inTok = true
			j := i + 1
			for j < len(r) && r[j] != '"' {
				if r[j] == '\\' && j+1 < len(r) {
					n := r[j+1]
					if n == '"' || n == '\\' || n == '$' || n == '`' {
						cur.WriteRune(n)
						j += 2
						continue
					}
				}
				cur.WriteRune(r[j])
				j++
			}
			if j >= len(r) {
				return nil, errors.New("unterminated double quote in the cURL command")
			}
			i = j
		case c == '\\' && i+1 < len(r):
			inTok = true
			cur.WriteRune(r[i+1])
			i++
		case unicode.IsSpace(c):
			if inTok {
				tokens = append(tokens, cur.String())
				cur.Reset()
				inTok = false
			}
		default:
			inTok = true
			cur.WriteRune(c)
		}
	}
	if inTok {
		tokens = append(tokens, cur.String())
	}
	return tokens, nil
}

// ansiEscape decodes one backslash escape of a $'...' string starting at
// r[at] (the backslash) and returns how many runes it consumed.
func ansiEscape(r []rune, at int, out *strings.Builder) int {
	n := r[at+1]
	switch n {
	case 'n':
		out.WriteRune('\n')
	case 'r':
		out.WriteRune('\r')
	case 't':
		out.WriteRune('\t')
	case '\\', '\'', '"':
		out.WriteRune(n)
	case 'u', 'x':
		digits := 4
		if n == 'x' {
			digits = 2
		}
		if at+2+digits <= len(r) {
			if v, err := strconv.ParseUint(string(r[at+2:at+2+digits]), 16, 32); err == nil {
				out.WriteRune(rune(v))
				return 2 + digits
			}
		}
		out.WriteRune('\\')
		out.WriteRune(n)
	default:
		out.WriteRune('\\')
		out.WriteRune(n)
	}
	return 2
}
