// Package snippets turns a prepared request into code for several tools and
// languages.
package snippets

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"volley/backend/models"
)

// Input is a fully resolved request (variables already expanded).
type Input struct {
	Method  string
	URL     string
	Headers []models.KeyValue
	Body    string             // text body; empty when there is none
	Binary  bool               // body exists but is not text
	Form    []models.FormField // resolved multipart fields, when multipart
}

type generator struct {
	label string
	fn    func(Input) string
}

var order = []string{"curl", "javascript-fetch", "node-axios", "python-requests", "go-nethttp", "php-curl"}

var generators = map[string]generator{
	"curl":             {"cURL", curl},
	"javascript-fetch": {"JavaScript (fetch)", jsFetch},
	"node-axios":       {"Node.js (axios)", nodeAxios},
	"python-requests":  {"Python (requests)", pythonRequests},
	"go-nethttp":       {"Go (net/http)", goNetHTTP},
	"php-curl":         {"PHP (cURL)", phpCurl},
}

// Languages lists the supported targets.
func Languages() []models.SnippetLanguage {
	out := make([]models.SnippetLanguage, 0, len(order))
	for _, id := range order {
		out = append(out, models.SnippetLanguage{ID: id, Label: generators[id].label})
	}
	return out
}

// Generate renders the request for the given language id.
func Generate(lang string, in Input) (string, error) {
	g, ok := generators[lang]
	if !ok {
		return "", fmt.Errorf("unknown snippet language %q", lang)
	}
	if in.Method == "" {
		in.Method = "GET"
	}
	in.Headers = cleanHeaders(in)
	return g.fn(in), nil
}

// cleanHeaders drops disabled headers, and the Content-Type of multipart
// bodies because every client sets its own boundary.
func cleanHeaders(in Input) []models.KeyValue {
	var out []models.KeyValue
	for _, h := range in.Headers {
		if !h.Enabled && h.Value == "" && h.Key == "" {
			continue
		}
		if len(in.Form) > 0 && strings.EqualFold(h.Key, "Content-Type") {
			continue
		}
		out = append(out, h)
	}
	return out
}

func isJSON(in Input) bool {
	for _, h := range in.Headers {
		if strings.EqualFold(h.Key, "Content-Type") && strings.Contains(strings.ToLower(h.Value), "json") {
			return json.Valid([]byte(in.Body))
		}
	}
	return false
}

func prettyJSON(s string) string {
	var buf bytes.Buffer
	if err := json.Indent(&buf, []byte(s), "", "  "); err != nil {
		return s
	}
	return buf.String()
}

func indent(s, pad string) string {
	lines := strings.Split(s, "\n")
	for i := 1; i < len(lines); i++ {
		lines[i] = pad + lines[i]
	}
	return strings.Join(lines, "\n")
}

// jsString renders s as a double quoted string literal valid in JS, Python
// and JSON.
func jsString(s string) string {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)
	return strings.TrimRight(buf.String(), "\n")
}

func shQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

func phpQuote(s string) string {
	return "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(s) + "'"
}

func sortedHeaders(in Input) []models.KeyValue {
	hs := append([]models.KeyValue(nil), in.Headers...)
	sort.SliceStable(hs, func(i, j int) bool { return strings.ToLower(hs[i].Key) < strings.ToLower(hs[j].Key) })
	return hs
}

func curl(in Input) string {
	var b strings.Builder
	b.WriteString("curl --request " + in.Method + " \\\n  --url " + shQuote(in.URL))
	for _, h := range in.Headers {
		b.WriteString(" \\\n  --header " + shQuote(h.Key+": "+h.Value))
	}
	switch {
	case len(in.Form) > 0:
		for _, f := range in.Form {
			if f.Type == "file" {
				b.WriteString(" \\\n  --form " + shQuote(f.Key+"=@"+f.Value))
			} else {
				b.WriteString(" \\\n  --form " + shQuote(f.Key+"="+f.Value))
			}
		}
	case in.Binary:
		b.WriteString(" \\\n  --data-binary '@/path/to/file'")
	case in.Body != "":
		b.WriteString(" \\\n  --data-raw " + shQuote(in.Body))
	}
	return b.String()
}

func jsFetch(in Input) string {
	var b strings.Builder
	var parts []string
	parts = append(parts, "  method: "+jsString(in.Method))
	if len(in.Headers) > 0 {
		var hs []string
		for _, h := range in.Headers {
			hs = append(hs, "    "+jsString(h.Key)+": "+jsString(h.Value))
		}
		parts = append(parts, "  headers: {\n"+strings.Join(hs, ",\n")+"\n  }")
	}
	switch {
	case len(in.Form) > 0:
		b.WriteString("const form = new FormData();\n")
		for _, f := range in.Form {
			if f.Type == "file" {
				b.WriteString("form.append(" + jsString(f.Key) + ", fileInput.files[0]); // " + f.Value + "\n")
			} else {
				b.WriteString("form.append(" + jsString(f.Key) + ", " + jsString(f.Value) + ");\n")
			}
		}
		b.WriteString("\n")
		parts = append(parts, "  body: form")
	case in.Binary:
		parts = append(parts, "  body: fileBlob // a Blob or File with the request body")
	case in.Body != "" && isJSON(in):
		parts = append(parts, "  body: JSON.stringify("+indent(prettyJSON(in.Body), "  ")+")")
	case in.Body != "":
		parts = append(parts, "  body: "+jsString(in.Body))
	}
	b.WriteString("const response = await fetch(" + jsString(in.URL) + ", {\n" + strings.Join(parts, ",\n") + "\n});\n")
	b.WriteString("const data = await response.text();\nconsole.log(response.status, data);")
	return b.String()
}

func nodeAxios(in Input) string {
	var b strings.Builder
	b.WriteString("const axios = require(\"axios\");\n\n")
	var parts []string
	parts = append(parts, "  method: "+jsString(strings.ToLower(in.Method)), "  url: "+jsString(in.URL))
	if len(in.Headers) > 0 {
		var hs []string
		for _, h := range in.Headers {
			hs = append(hs, "    "+jsString(h.Key)+": "+jsString(h.Value))
		}
		parts = append(parts, "  headers: {\n"+strings.Join(hs, ",\n")+"\n  }")
	}
	switch {
	case len(in.Form) > 0:
		b.WriteString("const form = new FormData();\n")
		for _, f := range in.Form {
			if f.Type == "file" {
				b.WriteString("form.append(" + jsString(f.Key) + ", fs.createReadStream(" + jsString(f.Value) + "));\n")
			} else {
				b.WriteString("form.append(" + jsString(f.Key) + ", " + jsString(f.Value) + ");\n")
			}
		}
		b.WriteString("\n")
		parts = append(parts, "  data: form")
	case in.Binary:
		parts = append(parts, "  data: fs.readFileSync('/path/to/file')")
	case in.Body != "" && isJSON(in):
		parts = append(parts, "  data: "+indent(prettyJSON(in.Body), "  "))
	case in.Body != "":
		parts = append(parts, "  data: "+jsString(in.Body))
	}
	b.WriteString("const response = await axios.request({\n" + strings.Join(parts, ",\n") + "\n});\n")
	b.WriteString("console.log(response.status, response.data);")
	return b.String()
}

func pythonRequests(in Input) string {
	var b strings.Builder
	b.WriteString("import requests\n\n")
	b.WriteString("url = " + jsString(in.URL) + "\n")
	if len(in.Headers) > 0 {
		b.WriteString("headers = {\n")
		for _, h := range sortedHeaders(in) {
			b.WriteString("    " + jsString(h.Key) + ": " + jsString(h.Value) + ",\n")
		}
		b.WriteString("}\n")
	}
	args := []string{strconv.Quote(in.Method), "url"}
	if len(in.Headers) > 0 {
		args = append(args, "headers=headers")
	}
	switch {
	case len(in.Form) > 0:
		var data, files []string
		for _, f := range in.Form {
			if f.Type == "file" {
				files = append(files, "    "+jsString(f.Key)+": open("+jsString(f.Value)+", \"rb\"),")
			} else {
				data = append(data, "    "+jsString(f.Key)+": "+jsString(f.Value)+",")
			}
		}
		if len(data) > 0 {
			b.WriteString("data = {\n" + strings.Join(data, "\n") + "\n}\n")
			args = append(args, "data=data")
		}
		if len(files) > 0 {
			b.WriteString("files = {\n" + strings.Join(files, "\n") + "\n}\n")
			args = append(args, "files=files")
		}
	case in.Binary:
		args = append(args, "data=open(\"/path/to/file\", \"rb\")")
	case in.Body != "":
		b.WriteString("payload = " + jsString(in.Body) + "\n")
		args = append(args, "data=payload")
	}
	b.WriteString("\nresponse = requests.request(" + strings.Join(args, ", ") + ")\n")
	b.WriteString("print(response.status_code, response.text)")
	return b.String()
}

func goNetHTTP(in Input) string {
	var b strings.Builder
	b.WriteString("package main\n\nimport (\n\t\"fmt\"\n\t\"io\"\n\t\"net/http\"\n")
	hasBody := in.Body != "" && len(in.Form) == 0 && !in.Binary
	if hasBody {
		b.WriteString("\t\"strings\"\n")
	}
	b.WriteString(")\n\nfunc main() {\n")
	switch {
	case len(in.Form) > 0:
		b.WriteString("\t// Multipart: build the body with mime/multipart (multipart.NewWriter).\n")
		b.WriteString("\tvar body io.Reader\n")
	case in.Binary:
		b.WriteString("\t// Binary body: open the file with os.Open and pass it as the body.\n\tvar body io.Reader\n")
	case hasBody:
		b.WriteString("\tbody := strings.NewReader(" + goString(in.Body) + ")\n")
	default:
		b.WriteString("\tvar body io.Reader\n")
	}
	b.WriteString("\treq, err := http.NewRequest(" + strconv.Quote(in.Method) + ", " + strconv.Quote(in.URL) + ", body)\n")
	b.WriteString("\tif err != nil {\n\t\tpanic(err)\n\t}\n")
	for _, h := range in.Headers {
		b.WriteString("\treq.Header.Add(" + strconv.Quote(h.Key) + ", " + strconv.Quote(h.Value) + ")\n")
	}
	b.WriteString("\n\tres, err := http.DefaultClient.Do(req)\n\tif err != nil {\n\t\tpanic(err)\n\t}\n\tdefer res.Body.Close()\n\n")
	b.WriteString("\tout, _ := io.ReadAll(res.Body)\n\tfmt.Println(res.Status, string(out))\n}")
	return b.String()
}

func goString(s string) string {
	if !strings.Contains(s, "`") && !strings.Contains(s, "\r") {
		return "`" + s + "`"
	}
	return strconv.Quote(s)
}

func phpCurl(in Input) string {
	var b strings.Builder
	b.WriteString("<?php\n$ch = curl_init();\ncurl_setopt_array($ch, [\n")
	b.WriteString("    CURLOPT_URL => " + phpQuote(in.URL) + ",\n")
	b.WriteString("    CURLOPT_CUSTOMREQUEST => " + phpQuote(in.Method) + ",\n")
	b.WriteString("    CURLOPT_RETURNTRANSFER => true,\n")
	if len(in.Headers) > 0 {
		b.WriteString("    CURLOPT_HTTPHEADER => [\n")
		for _, h := range in.Headers {
			b.WriteString("        " + phpQuote(h.Key+": "+h.Value) + ",\n")
		}
		b.WriteString("    ],\n")
	}
	switch {
	case len(in.Form) > 0:
		b.WriteString("    CURLOPT_POSTFIELDS => [\n")
		for _, f := range in.Form {
			if f.Type == "file" {
				b.WriteString("        " + phpQuote(f.Key) + " => new CURLFile(" + phpQuote(f.Value) + "),\n")
			} else {
				b.WriteString("        " + phpQuote(f.Key) + " => " + phpQuote(f.Value) + ",\n")
			}
		}
		b.WriteString("    ],\n")
	case in.Binary:
		b.WriteString("    CURLOPT_POSTFIELDS => file_get_contents('/path/to/file'),\n")
	case in.Body != "":
		b.WriteString("    CURLOPT_POSTFIELDS => " + phpQuote(in.Body) + ",\n")
	}
	b.WriteString("]);\n\n$response = curl_exec($ch);\n$status = curl_getinfo($ch, CURLINFO_HTTP_CODE);\ncurl_close($ch);\n\necho $status . \" \" . $response;")
	return b.String()
}
