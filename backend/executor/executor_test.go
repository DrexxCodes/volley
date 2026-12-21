package executor

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"volley/backend/models"
)

func newInput() Input {
	return Input{Settings: models.DefaultSettings(".")}
}

func TestRunEndToEnd(t *testing.T) {
	var gotAuth, gotCT, gotInherited, gotBody, gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotCT = r.Header.Get("Content-Type")
		gotInherited = r.Header.Get("X-Team")
		gotQuery = r.URL.RawQuery
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		http.SetCookie(w, &http.Cookie{Name: "sid", Value: "abc", HttpOnly: true})
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Token", "tok-123")
		_, _ = w.Write([]byte(`{"user":{"id":42,"name":"Ada"},"items":[1,2,3]}`))
	}))
	defer srv.Close()

	in := newInput()
	in.Globals = []models.KeyValue{{Key: "who", Value: "world", Enabled: true}}
	in.Env = []models.KeyValue{{Key: "base", Value: srv.URL, Enabled: true}, {Key: "tok", Value: "secret", Enabled: true}}
	in.Chain = []models.FolderMeta{{
		Name:    "col",
		Headers: []models.KeyValue{{Key: "X-Team", Value: "drexx", Enabled: true}},
		Auth:    models.Auth{Type: models.AuthBearer, Token: "{{tok}}"},
	}}

	req := models.Request{
		Method: "POST",
		URL:    "{{base}}/hello world?a=1",
		Body:   models.Body{Mode: models.BodyJSON, Raw: `{"hi":"{{who}}"}`},
		Assertions: []models.Assertion{
			{ID: "1", Enabled: true, Target: "status", Operator: "equals", Expected: "200"},
			{ID: "2", Enabled: true, Target: "json", Property: "user.name", Operator: "equals", Expected: "Ada"},
			{ID: "3", Enabled: true, Target: "json", Property: "items.length", Operator: "gte", Expected: "3"},
			{ID: "4", Enabled: true, Target: "header", Property: "x-token", Operator: "exists"},
			{ID: "5", Enabled: true, Target: "status", Operator: "equals", Expected: "201"},
		},
		Captures: []models.Capture{
			{ID: "c1", Enabled: true, Variable: "userId", Source: "json", Path: "user.id"},
			{ID: "c2", Enabled: true, Variable: "tokenH", Source: "header", Path: "X-Token"},
			{ID: "c3", Enabled: true, Variable: "nm", Source: "regex", Path: `"name":"(\w+)"`},
		},
	}
	resp := Run(context.Background(), req, in)
	if resp.Error != "" {
		t.Fatalf("unexpected error: %s", resp.Error)
	}
	if resp.Status != 200 || resp.BodyEncoding != "text" {
		t.Fatalf("status=%d enc=%s", resp.Status, resp.BodyEncoding)
	}
	if gotAuth != "Bearer secret" || gotCT != "application/json" || gotInherited != "drexx" {
		t.Fatalf("headers: auth=%q ct=%q team=%q", gotAuth, gotCT, gotInherited)
	}
	if gotBody != `{"hi":"world"}` || gotQuery != "a=1" {
		t.Fatalf("body=%q query=%q", gotBody, gotQuery)
	}
	if !strings.Contains(resp.Sent.URL, "hello%20world") {
		t.Fatalf("sent url not escaped: %s", resp.Sent.URL)
	}
	if len(resp.Cookies) != 1 || resp.Cookies[0].Name != "sid" || !resp.Cookies[0].HTTPOnly {
		t.Fatalf("cookies: %+v", resp.Cookies)
	}
	passed, failed := 0, 0
	for _, tr := range resp.Tests {
		if tr.Passed {
			passed++
		} else {
			failed++
		}
	}
	if passed != 4 || failed != 1 {
		b, _ := json.Marshal(resp.Tests)
		t.Fatalf("tests passed=%d failed=%d: %s", passed, failed, b)
	}
	if resp.EnvUpdates["userId"] != "42" || resp.EnvUpdates["tokenH"] != "tok-123" || resp.EnvUpdates["nm"] != "Ada" {
		t.Fatalf("captures: %+v", resp.EnvUpdates)
	}
	if resp.Timing.Total <= 0 || resp.Timing.Wait < 0 || resp.Timing.TCP <= 0 {
		t.Fatalf("timing: %+v", resp.Timing)
	}
	if len(resp.Unresolved) != 0 {
		t.Fatalf("unresolved: %v", resp.Unresolved)
	}
}

func TestUnresolvedAndErrors(t *testing.T) {
	resp := Run(context.Background(), models.Request{URL: "http://127.0.0.1:1/{{nope}}"}, newInput())
	if resp.Error == "" || resp.ErrorHint == "" {
		t.Fatalf("expected connection error with hint, got %+v", resp.Error)
	}
	if len(resp.Unresolved) != 1 || resp.Unresolved[0] != "nope" {
		t.Fatalf("unresolved: %v", resp.Unresolved)
	}
	empty := Run(context.Background(), models.Request{}, newInput())
	if !strings.Contains(empty.Error, "URL") {
		t.Fatalf("empty url error: %q", empty.Error)
	}
}

func TestRedirectAndOverrides(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/a", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/b", http.StatusFound) })
	mux.HandleFunc("/b", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(r.Header.Get("X-Run"))) })
	srv := httptest.NewServer(mux)
	defer srv.Close()

	in := newInput()
	in.Overrides = map[string]string{"run": "7"}
	req := models.Request{
		URL:     srv.URL + "/a",
		Headers: []models.KeyValue{{Key: "X-Run", Value: "{{run}}", Enabled: true}},
	}
	resp := Run(context.Background(), req, in)
	if resp.Body != "7" || len(resp.Redirects) != 1 || resp.Redirects[0].Status != 302 {
		t.Fatalf("body=%q redirects=%+v err=%s", resp.Body, resp.Redirects, resp.Error)
	}
	f := false
	req.Settings.FollowRedirects = &f
	resp = Run(context.Background(), req, in)
	if resp.Status != 302 {
		t.Fatalf("expected 302 without following, got %d", resp.Status)
	}
}

func TestBodyModes(t *testing.T) {
	var gotCT, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotCT = r.Header.Get("Content-Type")
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
	}))
	defer srv.Close()

	form := models.Request{Method: "POST", URL: srv.URL, Body: models.Body{
		Mode: models.BodyURLEncoded,
		Form: []models.FormField{{Key: "a b", Value: "x&y", Type: "text", Enabled: true}, {Key: "off", Value: "1", Enabled: false}},
	}}
	Run(context.Background(), form, newInput())
	if gotCT != "application/x-www-form-urlencoded" || gotBody != "a+b=x%26y" {
		t.Fatalf("form: ct=%q body=%q", gotCT, gotBody)
	}

	gql := models.Request{Method: "POST", URL: srv.URL, Body: models.Body{
		Mode: models.BodyGraphQL, GraphQL: &models.GraphQLBody{Query: "{ me { id } }", Variables: `{"n":1}`},
	}}
	Run(context.Background(), gql, newInput())
	if gotCT != "application/json" || !strings.Contains(gotBody, `"query":"{ me { id } }"`) || !strings.Contains(gotBody, `"variables":{"n":1}`) {
		t.Fatalf("graphql: ct=%q body=%q", gotCT, gotBody)
	}

	mp := models.Request{Method: "POST", URL: srv.URL, Body: models.Body{
		Mode: models.BodyMultipart,
		Form: []models.FormField{{Key: "f", Value: "v", Type: "text", Enabled: true}},
	}}
	Run(context.Background(), mp, newInput())
	if !strings.HasPrefix(gotCT, "multipart/form-data; boundary=") || !strings.Contains(gotBody, `name="f"`) {
		t.Fatalf("multipart: ct=%q", gotCT)
	}
}

type fakeScripter struct{}

func (fakeScripter) Run(phase, code string, in ScriptInput) ScriptResult {
	out := ScriptResult{Request: in.Request, EnvSet: map[string]string{}}
	if phase == "pre" {
		out.Request.Headers = copyMap(in.Request.Headers)
		out.Request.Headers["X-Signed"] = "yes"
		out.EnvSet["fromPre"] = "1"
	} else {
		out.Tests = []models.TestResult{{Name: "scripted", Passed: in.Response.Status == 200, Source: "script"}}
		out.Logs = []string{"hello"}
	}
	return out
}

func TestScripterHooks(t *testing.T) {
	var gotSigned string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotSigned = r.Header.Get("X-Signed")
	}))
	defer srv.Close()
	in := newInput()
	in.Scripter = fakeScripter{}
	req := models.Request{URL: srv.URL, PreScript: "x", PostScript: "y"}
	resp := Run(context.Background(), req, in)
	if gotSigned != "yes" || resp.EnvUpdates["fromPre"] != "1" {
		t.Fatalf("pre hook: signed=%q env=%v", gotSigned, resp.EnvUpdates)
	}
	if len(resp.Tests) != 1 || !resp.Tests[0].Passed || len(resp.Logs) != 1 {
		t.Fatalf("post hook: %+v logs=%v", resp.Tests, resp.Logs)
	}
}
