package executor

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"

	"volley/backend/assertions"
	"volley/backend/httpengine"
	"volley/backend/jsonpath"
	"volley/backend/models"
)

// Run prepares, sends and post-processes one request. It never returns nil;
// failures are reported in Response.Error.
func Run(ctx context.Context, req models.Request, in Input) *models.Response {
	prep, err := Prepare(ctx, req, in)
	if err != nil {
		resp := models.NewResponse()
		resp.Error = err.Error()
		finish(resp, prep)
		return resp
	}
	eng, err := httpengine.New(prep.Opts)
	if err != nil {
		resp := models.NewResponse()
		resp.Error = err.Error()
		finish(resp, prep)
		return resp
	}
	resp := eng.Do(ctx, prep.Spec)
	eng.Close()
	finish(resp, prep)
	if resp.Error == "" {
		postProcess(resp, prep, in)
	}
	return resp
}

// finish copies the bookkeeping shared by success and failure paths.
func finish(resp *models.Response, prep *Prepared) {
	if prep == nil {
		return
	}
	resp.Logs = append(resp.Logs, prep.Logs...)
	resp.Tests = append(resp.Tests, prep.Tests...)
	resp.Unresolved = prep.Resolver.Missing()
	if len(prep.EnvUpdates) > 0 {
		if resp.EnvUpdates == nil {
			resp.EnvUpdates = map[string]string{}
		}
		for k, v := range prep.EnvUpdates {
			resp.EnvUpdates[k] = v
		}
	}
}

func postProcess(resp *models.Response, prep *Prepared, in Input) {
	resp.Tests = append(resp.Tests, assertions.Evaluate(prep.Request.Assertions, resp)...)
	applyCaptures(prep, resp)
	if strings.TrimSpace(prep.Request.PostScript) != "" {
		runPost(prep, resp, in)
	}
	if len(prep.EnvUpdates) > 0 {
		if resp.EnvUpdates == nil {
			resp.EnvUpdates = map[string]string{}
		}
		for k, v := range prep.EnvUpdates {
			resp.EnvUpdates[k] = v
		}
	}
}

func runPost(prep *Prepared, resp *models.Response, in Input) {
	if in.Scripter == nil {
		resp.Logs = append(resp.Logs, "[post-response script skipped: the scripting engine is not available]")
		return
	}
	hdr := map[string]string{}
	for _, h := range resp.Headers {
		k := strings.ToLower(h.Key)
		if old, ok := hdr[k]; ok {
			hdr[k] = old + ", " + h.Value
		} else {
			hdr[k] = h.Value
		}
	}
	body := ""
	if resp.BodyEncoding == "text" {
		body = resp.Body
	}
	sh := map[string]string{}
	for _, h := range prep.Spec.Headers {
		sh[h.Key] = h.Value
	}
	out := in.Scripter.Run("post", prep.Request.PostScript, ScriptInput{
		Request: ScriptRequest{URL: prep.Spec.URL, Method: prep.Spec.Method, Headers: sh, Body: string(prep.Spec.Body)},
		Response: &ScriptResponse{
			Status: resp.Status, StatusText: resp.StatusText, Headers: hdr,
			TimeMs: resp.Timing.Total, Size: resp.Size, Body: body,
		},
		Env: prep.Resolver.Merged(),
	})
	resp.Logs = append(resp.Logs, out.Logs...)
	resp.Tests = append(resp.Tests, out.Tests...)
	applyEnv(prep, out)
	if out.Error != "" {
		resp.Tests = append(resp.Tests, models.TestResult{
			Name: "Post-response script", Passed: false, Message: out.Error, Source: "script",
		})
	}
}

// applyCaptures extracts values from the response into variables.
func applyCaptures(prep *Prepared, resp *models.Response) {
	var doc any
	docOK, docTried := false, false
	for _, c := range prep.Request.Captures {
		if !c.Enabled || strings.TrimSpace(c.Variable) == "" {
			continue
		}
		var val string
		found := false
		switch c.Source {
		case "json":
			if !docTried {
				docTried = true
				docOK = resp.BodyEncoding == "text" && json.Unmarshal([]byte(resp.Body), &doc) == nil
			}
			if docOK {
				if v, ok := jsonpath.Get(doc, c.Path); ok {
					val, found = jsonpath.ToString(v), true
				}
			}
		case "header":
			for _, h := range resp.Headers {
				if strings.EqualFold(h.Key, strings.TrimSpace(c.Path)) {
					val, found = h.Value, true
					break
				}
			}
		case "regex":
			if re, err := regexp.Compile(c.Path); err == nil && resp.BodyEncoding == "text" {
				if m := re.FindStringSubmatch(resp.Body); m != nil {
					val, found = m[0], true
					if len(m) > 1 {
						val = m[1]
					}
				}
			}
		}
		if !found {
			resp.Logs = append(resp.Logs, "[extract] "+c.Variable+": no match for "+c.Path)
			continue
		}
		prep.Resolver.Set(c.Variable, val)
		prep.EnvUpdates[c.Variable] = val
	}
}
