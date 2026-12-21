// Package executor turns a saved or draft request into a sent request and a
// processed response. It resolves variables (globals, collection and folder
// variables, environment, runtime overrides), merges inherited headers and
// auth, builds the body, runs pre and post scripts, evaluates assertions and
// extracts captures.
//
// Scripting is injected through the Scripter interface so this package does
// not depend on a JavaScript engine.
package executor

import (
	"net/http"

	"volley/backend/models"
)

// ScriptRequest is the mutable request view given to pre-request scripts.
type ScriptRequest struct {
	URL     string
	Method  string
	Headers map[string]string
	Body    string
}

// ScriptResponse is the read only response view given to post-response
// scripts. Header names are lowercased.
type ScriptResponse struct {
	Status     int
	StatusText string
	Headers    map[string]string
	TimeMs     float64
	Size       int64
	Body       string
}

// ScriptInput is everything a script can see.
type ScriptInput struct {
	Request  ScriptRequest
	Response *ScriptResponse // nil for pre-request scripts
	Env      map[string]string
}

// ScriptResult is what a script run produced.
type ScriptResult struct {
	Request  ScriptRequest
	EnvSet   map[string]string
	EnvUnset []string
	Logs     []string
	Tests    []models.TestResult
	Error    string
}

// Scripter runs user scripts. phase is "pre" or "post".
type Scripter interface {
	Run(phase, code string, in ScriptInput) ScriptResult
}

// Input is the context a request runs in.
type Input struct {
	Settings  models.Settings
	Chain     []models.FolderMeta // ancestors, collection first
	Globals   []models.KeyValue
	Env       []models.KeyValue // active environment variables
	Overrides map[string]string // runtime variables (highest priority)
	Jar       http.CookieJar
	Scripter  Scripter
}
