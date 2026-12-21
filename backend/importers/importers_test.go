package importers

import (
	"strings"
	"testing"

	"volley/backend/models"
)

func TestParseCurlChromeStyle(t *testing.T) {
	cmd := `curl 'https://api.example.com/v1/users?page=2&q=a%20b' \
  -H 'accept: application/json' \
  -H 'content-type: application/json' \
  -H $'x-note: caf\u00e9' \
  -u 'ada:s3cret' \
  --data-raw $'{"name":"Ada","bio":"line1\\nline2"}' \
  --compressed -k -L`
	req, err := ParseCurl(cmd)
	if err != nil {
		t.Fatal(err)
	}
	if req.Method != "POST" || req.URL != "https://api.example.com/v1/users?page=2&q=a%20b" {
		t.Fatalf("method/url: %s %s", req.Method, req.URL)
	}
	if len(req.Params) != 2 || req.Params[1].Value != "a b" {
		t.Fatalf("params: %+v", req.Params)
	}
	if req.Body.Mode != models.BodyJSON || !strings.Contains(req.Body.Raw, `"name":"Ada"`) {
		t.Fatalf("body: %+v", req.Body)
	}
	if req.Auth.Type != models.AuthBasic || req.Auth.Username != "ada" || req.Auth.Password != "s3cret" {
		t.Fatalf("auth: %+v", req.Auth)
	}
	if req.Settings.VerifyTLS == nil || *req.Settings.VerifyTLS || req.Settings.FollowRedirects == nil || !*req.Settings.FollowRedirects {
		t.Fatalf("settings: %+v", req.Settings)
	}
	found := false
	for _, h := range req.Headers {
		if h.Key == "x-note" && h.Value == "café" {
			found = true
		}
	}
	if !found {
		t.Fatalf("ansi-c header not decoded: %+v", req.Headers)
	}
}

func TestParseCurlVariants(t *testing.T) {
	r, err := ParseCurl(`curl -sSL -X PUT -d "a=1&b=two words" -H "Content-Type: application/x-www-form-urlencoded" example.com/x`)
	if err != nil {
		t.Fatal(err)
	}
	if r.Method != "PUT" || r.URL != "http://example.com/x" || r.Body.Mode != models.BodyURLEncoded || len(r.Body.Form) != 2 {
		t.Fatalf("%+v", r)
	}
	for _, h := range r.Headers {
		if strings.EqualFold(h.Key, "content-type") {
			t.Fatal("content-type header should be implied by the body mode")
		}
	}
	f, err := ParseCurl(`curl -F 'name=Ada' -F 'avatar=@/tmp/a.png;type=image/png' https://x.dev/up`)
	if err != nil {
		t.Fatal(err)
	}
	if f.Body.Mode != models.BodyMultipart || f.Body.Form[1].Type != "file" || f.Body.Form[1].Value != "/tmp/a.png" || f.Method != "POST" {
		t.Fatalf("%+v", f)
	}
	g, _ := ParseCurl(`curl -G -d 'q=go' https://x.dev/s`)
	if g.URL != "https://x.dev/s?q=go" || g.Method != "GET" {
		t.Fatalf("%+v", g)
	}
	if _, err := ParseCurl(`curl 'unterminated`); err == nil {
		t.Fatal("expected unterminated quote error")
	}
	if _, err := ParseCurl(`curl -X POST`); err == nil {
		t.Fatal("expected missing URL error")
	}
}

const postmanSample = `{
 "info": {"name": "Shop API", "schema": "https://schema.getpostman.com/json/collection/v2.1.0/collection.json"},
 "auth": {"type": "bearer", "bearer": [{"key": "token", "value": "{{tok}}"}]},
 "variable": [{"key": "host", "value": "https://shop.test"}],
 "item": [
  {"name": "Products", "item": [
    {"name": "List", "request": {"method": "GET", "header": [{"key": "X-A", "value": "1", "disabled": true}],
      "url": {"raw": "{{host}}/products?limit=10", "query": [{"key": "limit", "value": "10"}]}}},
    {"name": "Create", "event": [{"listen": "test", "script": {"exec": ["pm.test('x')"]}}],
      "request": {"method": "POST", "url": "{{host}}/products", "auth": {"type": "noauth"},
      "body": {"mode": "raw", "raw": "{\"a\":1}", "options": {"raw": {"language": "json"}}}}}
  ]}
 ]}`

func TestPostmanImportAndExport(t *testing.T) {
	if Detect(postmanSample) != FormatPostman {
		t.Fatal("detect")
	}
	res, err := Parse("auto", postmanSample)
	if err != nil {
		t.Fatal(err)
	}
	b := res.Bundles[0]
	if b.Name != "Shop API" || b.Meta.Auth.Type != models.AuthBearer || len(b.Meta.Variables) != 1 {
		t.Fatalf("bundle: %+v", b.Meta)
	}
	f := b.Folders[0]
	if len(f.Requests) != 2 || f.Requests[0].URL != "{{host}}/products?limit=10" || f.Requests[0].Headers[0].Enabled {
		t.Fatalf("requests: %+v", f.Requests)
	}
	if f.Requests[1].Auth.Type != models.AuthNone || f.Requests[1].Body.Mode != models.BodyJSON {
		t.Fatalf("create: %+v", f.Requests[1])
	}
	if len(res.Warnings) == 0 {
		t.Fatal("expected a scripts warning")
	}
	out, err := ExportPostman(b)
	if err != nil {
		t.Fatal(err)
	}
	again, err := Parse("postman", string(out))
	if err != nil {
		t.Fatalf("re-import: %v\n%s", err, out)
	}
	if again.Bundles[0].Folders[0].Requests[1].Body.Raw != `{"a":1}` {
		t.Fatalf("round trip lost body: %+v", again.Bundles[0].Folders[0].Requests[1].Body)
	}
}

func TestPostmanEnvironment(t *testing.T) {
	res, err := Parse("auto", `{"name":"Staging","values":[{"key":"a","value":"1","enabled":true},{"key":"s","value":"x","type":"secret"}]}`)
	if err != nil {
		t.Fatal(err)
	}
	e := res.Environments[0]
	if e.Name != "Staging" || len(e.Variables) != 2 || !e.Variables[1].Secret {
		t.Fatalf("%+v", e)
	}
}

const insomniaSample = `{"_type":"export","__export_format":4,"resources":[
 {"_id":"wrk_1","_type":"workspace","name":"My Space"},
 {"_id":"fld_1","_type":"request_group","parentId":"wrk_1","name":"Users","metaSortKey":1},
 {"_id":"req_1","_type":"request","parentId":"fld_1","name":"Get user","method":"GET","url":"{{ _.base }}/users/1",
   "parameters":[{"name":"x","value":"y"}],"authentication":{"type":"bearer","token":"{{ _.token }}"},"metaSortKey":2},
 {"_id":"req_2","_type":"request","parentId":"wrk_1","name":"Login","method":"POST","url":"{{ _.base }}/login",
   "body":{"mimeType":"application/json","text":"{\"u\":\"{{ _.user }}\"}"},"metaSortKey":3},
 {"_id":"env_1","_type":"environment","parentId":"wrk_1","name":"Base Environment","data":{"base":"https://x.test"}},
 {"_id":"env_2","_type":"environment","parentId":"env_1","name":"Prod","data":{"token":"abc","nested":{"k":"v"}}}
]}`

func TestInsomniaImport(t *testing.T) {
	if Detect(insomniaSample) != FormatInsomnia {
		t.Fatal("detect")
	}
	res, err := Parse("auto", insomniaSample)
	if err != nil {
		t.Fatal(err)
	}
	b := res.Bundles[0]
	if b.Name != "My Space" || len(b.Folders) != 1 || len(b.Requests) != 1 {
		t.Fatalf("shape: %d folders %d requests", len(b.Folders), len(b.Requests))
	}
	get := b.Folders[0].Requests[0]
	if get.URL != "{{base}}/users/1?x=y" || get.Auth.Token != "{{token}}" {
		t.Fatalf("get: %+v", get)
	}
	if b.Requests[0].Body.Mode != models.BodyJSON || !strings.Contains(b.Requests[0].Body.Raw, "{{user}}") {
		t.Fatalf("login body: %+v", b.Requests[0].Body)
	}
	if len(res.Environments) != 1 {
		t.Fatalf("envs: %+v", res.Environments)
	}
	vars := map[string]string{}
	for _, v := range res.Environments[0].Variables {
		vars[v.Key] = v.Value
	}
	if vars["base"] != "https://x.test" || vars["token"] != "abc" || vars["nested.k"] != "v" {
		t.Fatalf("env vars: %v", vars)
	}
}

const openapiSample = `{
 "openapi": "3.0.0",
 "info": {"title": "Pets", "description": "Pet store"},
 "servers": [{"url": "https://pets.test/v2/"}],
 "components": {
   "securitySchemes": {"bearerAuth": {"type": "http", "scheme": "bearer"}},
   "schemas": {"Pet": {"type": "object", "properties": {"name": {"type": "string"}, "tags": {"type": "array", "items": {"type": "string"}}, "age": {"type": "integer"}}}}
 },
 "paths": {
   "/pets": {
     "get": {"tags": ["pets"], "summary": "List pets", "parameters": [{"name": "limit", "in": "query", "schema": {"type": "integer", "default": 20}}, {"name": "tag", "in": "query", "required": true, "schema": {"type": "string"}}]},
     "post": {"tags": ["pets"], "summary": "Add pet", "requestBody": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/Pet"}}}}}
   },
   "/pets/{petId}": {
     "get": {"tags": ["pets"], "operationId": "getPet", "parameters": [{"name": "petId", "in": "path", "required": true, "schema": {"type": "string"}}]}
   }
 }}`

func TestOpenAPIImport(t *testing.T) {
	if Detect(openapiSample) != FormatOpenAPI {
		t.Fatal("detect")
	}
	res, err := Parse("auto", openapiSample)
	if err != nil {
		t.Fatal(err)
	}
	b := res.Bundles[0]
	if b.Name != "Pets" || b.Meta.Auth.Type != models.AuthBearer {
		t.Fatalf("meta: %+v", b.Meta)
	}
	vars := map[string]string{}
	for _, v := range b.Meta.Variables {
		vars[v.Key] = v.Value
	}
	if vars["baseUrl"] != "https://pets.test/v2" || vars["petId"] != "1" {
		t.Fatalf("vars: %v", vars)
	}
	reqs := b.Folders[0].Requests
	if len(reqs) != 3 {
		t.Fatalf("requests: %d", len(reqs))
	}
	list := reqs[0]
	if list.Params[0].Value != "20" {
		t.Fatalf("default value mangled: %q", list.Params[0].Value)
	}
	if list.Name != "List pets" || list.URL != "{{baseUrl}}/pets?tag=string" || len(list.Params) != 2 || list.Params[0].Enabled {
		t.Fatalf("list: %+v", list)
	}
	add := reqs[1]
	if add.Body.Mode != models.BodyJSON || !strings.Contains(add.Body.Raw, `"name": "string"`) || !strings.Contains(add.Body.Raw, `"tags": [`) {
		t.Fatalf("add body: %s", add.Body.Raw)
	}
	if reqs[2].URL != "{{baseUrl}}/pets/{{petId}}" {
		t.Fatalf("path var: %s", reqs[2].URL)
	}
}

func TestDetectUnknown(t *testing.T) {
	if Detect("hello") != "" {
		t.Fatal("should not detect")
	}
	if _, err := Parse("auto", "hello"); err == nil {
		t.Fatal("expected error")
	}
	if _, err := Parse("openapi", "openapi: 3.0.0\n"); err == nil || !strings.Contains(err.Error(), "YAML") {
		t.Fatalf("expected yaml message, got %v", err)
	}
}
