package snippets

import (
	"strings"
	"testing"

	"volley/backend/models"
)

func sample() Input {
	return Input{
		Method: "POST",
		URL:    "https://api.test/items?a=1",
		Headers: []models.KeyValue{
			{Key: "Content-Type", Value: "application/json", Enabled: true},
			{Key: "X-Note", Value: "it's", Enabled: true},
		},
		Body: `{"name":"Ada","n":1}`,
	}
}

func TestAllLanguagesRender(t *testing.T) {
	for _, l := range Languages() {
		out, err := Generate(l.ID, sample())
		if err != nil || strings.TrimSpace(out) == "" {
			t.Fatalf("%s: %q %v", l.ID, out, err)
		}
		if !strings.Contains(out, "api.test/items?a=1") {
			t.Fatalf("%s lacks the URL:\n%s", l.ID, out)
		}
		if !strings.Contains(out, "Ada") {
			t.Fatalf("%s lacks the body:\n%s", l.ID, out)
		}
	}
	if _, err := Generate("cobol", sample()); err == nil {
		t.Fatal("unknown language must fail")
	}
}

func TestCurlQuoting(t *testing.T) {
	out, _ := Generate("curl", sample())
	want := "curl --request POST \\\n  --url 'https://api.test/items?a=1' \\\n  --header 'Content-Type: application/json' \\\n  --header 'X-Note: it'\\''s' \\\n  --data-raw '{\"name\":\"Ada\",\"n\":1}'"
	if out != want {
		t.Fatalf("got:\n%s\nwant:\n%s", out, want)
	}
}

func TestMultipart(t *testing.T) {
	in := Input{Method: "POST", URL: "https://x.test/up",
		Headers: []models.KeyValue{{Key: "Content-Type", Value: "multipart/form-data; boundary=zzz", Enabled: true}},
		Form: []models.FormField{
			{Key: "name", Value: "Ada", Type: "text", Enabled: true},
			{Key: "avatar", Value: "/tmp/a.png", Type: "file", Enabled: true},
		}}
	out, _ := Generate("curl", in)
	if !strings.Contains(out, "--form 'name=Ada'") || !strings.Contains(out, "--form 'avatar=@/tmp/a.png'") || strings.Contains(out, "boundary") {
		t.Fatalf("curl multipart:\n%s", out)
	}
	py, _ := Generate("python-requests", in)
	if !strings.Contains(py, "files = {") || strings.Contains(py, "boundary") {
		t.Fatalf("python multipart:\n%s", py)
	}
}

func TestFetchUsesJSONLiteral(t *testing.T) {
	out, _ := Generate("javascript-fetch", sample())
	if !strings.Contains(out, "JSON.stringify({") || !strings.Contains(out, `"name": "Ada"`) {
		t.Fatalf("fetch json:\n%s", out)
	}
}
