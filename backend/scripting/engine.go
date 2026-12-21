// Package scripting runs the JavaScript pre-request and post-response scripts
// with goja, a pure Go ECMAScript engine. The script API (`volley`,
// `console`) is defined in prelude.js on top of a few native functions
// registered here.
package scripting

import (
	"crypto/hmac"
	"crypto/md5" //nolint:gosec // exposed to scripts for API signing, not for security
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"github.com/dop251/goja"

	"volley/backend/executor"
	"volley/backend/models"
)

//go:embed prelude.js
var prelude string

// Timeout is the maximum run time of one script.
const Timeout = 5 * time.Second

// Engine implements executor.Scripter.
type Engine struct{}

// New returns a script engine.
func New() *Engine { return &Engine{} }

type inputDoc struct {
	Request  requestDoc   `json:"request"`
	Response *responseDoc `json:"response"`
}

type requestDoc struct {
	URL     string            `json:"url"`
	Method  string            `json:"method"`
	Headers map[string]string `json:"headers"`
	Body    string            `json:"body"`
}

type responseDoc struct {
	Status     int               `json:"status"`
	StatusText string            `json:"statusText"`
	Headers    map[string]string `json:"headers"`
	Time       float64           `json:"time"`
	Size       int64             `json:"size"`
	Body       string            `json:"body"`
}

// Run executes code in a fresh runtime. phase is "pre" or "post".
func (e *Engine) Run(phase, code string, in executor.ScriptInput) executor.ScriptResult {
	out := executor.ScriptResult{
		Request:  in.Request,
		EnvSet:   map[string]string{},
		EnvUnset: []string{},
		Logs:     []string{},
		Tests:    []models.TestResult{},
	}
	env := make(map[string]string, len(in.Env))
	for k, v := range in.Env {
		env[k] = v
	}
	unset := map[string]bool{}

	doc := inputDoc{Request: requestDoc{
		URL: in.Request.URL, Method: in.Request.Method, Headers: in.Request.Headers, Body: in.Request.Body,
	}}
	if doc.Request.Headers == nil {
		doc.Request.Headers = map[string]string{}
	}
	if in.Response != nil {
		doc.Response = &responseDoc{
			Status: in.Response.Status, StatusText: in.Response.StatusText, Headers: in.Response.Headers,
			Time: in.Response.TimeMs, Size: in.Response.Size, Body: in.Response.Body,
		}
	}
	raw, err := json.Marshal(doc)
	if err != nil {
		out.Error = err.Error()
		return out
	}

	vm := goja.New()
	var timedOut atomic.Bool
	timer := time.AfterFunc(Timeout, func() {
		timedOut.Store(true)
		vm.Interrupt("timeout")
	})
	defer timer.Stop()

	natives := map[string]any{
		"__input": string(raw),
		"__envGet": func(k string) any {
			if unset[k] {
				return nil
			}
			if v, ok := env[k]; ok {
				return v
			}
			return nil
		},
		"__envSet": func(k, v string) {
			env[k] = v
			delete(unset, k)
			out.EnvSet[k] = v
		},
		"__envUnset": func(k string) {
			delete(env, k)
			delete(out.EnvSet, k)
			unset[k] = true
		},
		"__log": func(s string) { out.Logs = append(out.Logs, s) },
		"__testResult": func(name string, passed bool, msg string) {
			out.Tests = append(out.Tests, models.TestResult{Name: name, Passed: passed, Message: msg, Source: "script"})
		},
		"__sha256": func(s string) string {
			sum := sha256.Sum256([]byte(s))
			return hex.EncodeToString(sum[:])
		},
		"__md5": func(s string) string {
			sum := md5.Sum([]byte(s)) //nolint:gosec
			return hex.EncodeToString(sum[:])
		},
		"__hmacSha256": func(key, s string) string {
			m := hmac.New(sha256.New, []byte(key))
			m.Write([]byte(s))
			return hex.EncodeToString(m.Sum(nil))
		},
		"__b64enc": func(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) },
		"__b64dec": func(s string) string {
			b, err := base64.StdEncoding.DecodeString(s)
			if err != nil {
				b, err = base64.RawStdEncoding.DecodeString(s)
				if err != nil {
					return ""
				}
			}
			return string(b)
		},
	}
	for name, v := range natives {
		if err := vm.Set(name, v); err != nil {
			out.Error = "script engine setup failed: " + err.Error()
			return out
		}
	}
	if _, err := vm.RunString(prelude); err != nil {
		out.Error = "script engine setup failed: " + err.Error()
		return out
	}

	_, runErr := vm.RunString(code)
	if runErr != nil {
		out.Error = describe(runErr, timedOut.Load())
	}
	for k := range unset {
		out.EnvUnset = append(out.EnvUnset, k)
	}

	// Read back the request (pre-request scripts may have changed it).
	if res, err := vm.RunString("__output()"); err == nil && runErr == nil {
		var back requestDoc
		if json.Unmarshal([]byte(res.String()), &back) == nil {
			out.Request = executor.ScriptRequest{URL: back.URL, Method: back.Method, Headers: back.Headers, Body: back.Body}
			if out.Request.Headers == nil {
				out.Request.Headers = map[string]string{}
			}
		}
	}
	return out
}

func describe(err error, timedOut bool) string {
	if timedOut {
		return fmt.Sprintf("script timed out after %s", Timeout)
	}
	var ex *goja.Exception
	if errors.As(err, &ex) {
		msg := ex.Value().String()
		if i := strings.Index(msg, "\n"); i >= 0 {
			msg = msg[:i]
		}
		return msg
	}
	return err.Error()
}

var _ executor.Scripter = (*Engine)(nil)
