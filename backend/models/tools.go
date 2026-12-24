package models

// AppInfo describes the running application.
type AppInfo struct {
	Name         string `json:"name"`
	Version      string `json:"version"`
	Platform     string `json:"platform"`
	ConfigDir    string `json:"configDir"`
	WorkspaceDir string `json:"workspaceDir"`
}

// SnippetLanguage is one code generation target.
type SnippetLanguage struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// ImportSummary reports what an import created.
type ImportSummary struct {
	Format       string   `json:"format"`
	Collections  []string `json:"collections"` // tree paths
	Requests     int      `json:"requests"`
	Environments int      `json:"environments"`
	Warnings     []string `json:"warnings"`
}

// ExportedFile is returned by exports; the UI turns it into a download.
type ExportedFile struct {
	FileName string `json:"fileName"`
	MimeType string `json:"mimeType"`
	Content  string `json:"content"`
}

// RunConfig configures the collection runner. Path may be a collection, a
// folder or a single request.
type RunConfig struct {
	Path       string `json:"path"`
	Iterations int    `json:"iterations"`
	DelayMs    int    `json:"delayMs"`
	StopOnFail bool   `json:"stopOnFail"`
}

// RunResult is the outcome of one request inside a run.
type RunResult struct {
	Iteration  int          `json:"iteration"`
	Path       string       `json:"path"`
	Name       string       `json:"name"`
	Method     string       `json:"method"`
	URL        string       `json:"url"`
	Status     int          `json:"status"`
	StatusText string       `json:"statusText"`
	TimeMs     float64      `json:"timeMs"`
	Size       int64        `json:"size"`
	Error      string       `json:"error,omitempty"`
	Passed     int          `json:"passed"`
	Failed     int          `json:"failed"`
	Tests      []TestResult `json:"tests"`
}

// RunSummary is the final result of a collection run.
type RunSummary struct {
	Total       int         `json:"total"`
	Passed      int         `json:"passed"` // requests without errors or failed tests
	Failed      int         `json:"failed"`
	TestsPassed int         `json:"testsPassed"`
	TestsFailed int         `json:"testsFailed"`
	DurationMs  float64     `json:"durationMs"`
	Cancelled   bool        `json:"cancelled"`
	Results     []RunResult `json:"results"`
}

// LoadConfig configures a load test. Set DurationSec or TotalRequests (or both,
// the first limit reached wins). Request is used as is when Path is empty.
type LoadConfig struct {
	Path          string   `json:"path"`
	Request       *Request `json:"request,omitempty"`
	Concurrency   int      `json:"concurrency"`
	DurationSec   int      `json:"durationSec"`
	TotalRequests int      `json:"totalRequests"` // passes, for a flow
	// Steps is used by RunLoadFlow: requests run in order as one pass.
	Steps []Request `json:"steps,omitempty"`
}

// StepOutcome is what happened to one request of a flow.
type StepOutcome struct {
	Iteration    int      `json:"iteration"`
	User         int      `json:"user"`
	Step         int      `json:"step"`
	Name         string   `json:"name"`
	Method       string   `json:"method"`
	URL          string   `json:"url"`
	Status       int      `json:"status"`
	Ms           float64  `json:"ms"`
	OK           bool     `json:"ok"`
	Error        string   `json:"error"`
	Logs         []string `json:"logs"`
	RequestBody  string   `json:"requestBody"`
	ResponseBody string   `json:"responseBody"`
}

// LoadStep sums up one step of a flow.
type LoadStep struct {
	Name   string  `json:"name"`
	Count  int     `json:"count"`
	Errors int     `json:"errors"`
	AvgMs  float64 `json:"avgMs"`
	P95Ms  float64 `json:"p95Ms"`
}

// LoadSecond is one bucket of the load test time series.
type LoadSecond struct {
	Second int     `json:"second"`
	Count  int     `json:"count"`
	Errors int     `json:"errors"`
	AvgMs  float64 `json:"avgMs"`
}

// LoadProgress is emitted about once per second during a load test.
type LoadProgress struct {
	ElapsedSec float64 `json:"elapsedSec"`
	Sent       int     `json:"sent"`
	Success    int     `json:"success"`
	Errors     int     `json:"errors"`
	RPS        float64 `json:"rps"`
	AvgMs      float64 `json:"avgMs"`
}

// LoadResult is the final result of a load test.
type LoadResult struct {
	Total        int            `json:"total"`
	Success      int            `json:"success"`
	Errors       int            `json:"errors"`
	DurationSec  float64        `json:"durationSec"`
	RPS          float64        `json:"rps"`
	MinMs        float64        `json:"minMs"`
	MaxMs        float64        `json:"maxMs"`
	AvgMs        float64        `json:"avgMs"`
	P50Ms        float64        `json:"p50Ms"`
	P90Ms        float64        `json:"p90Ms"`
	P95Ms        float64        `json:"p95Ms"`
	P99Ms        float64        `json:"p99Ms"`
	BytesTotal   int64          `json:"bytesTotal"`
	StatusCodes  map[string]int `json:"statusCodes"`
	ErrorSamples map[string]int `json:"errorSamples"`
	Series       []LoadSecond   `json:"series"`
	Cancelled    bool           `json:"cancelled"`
	Steps        []LoadStep     `json:"steps,omitempty"`
}

// MockRoute is one route of the local mock server. Path supports :param
// segments and a trailing * wildcard. Body may use {{params.x}},
// {{query.x}}, {{header.x}}, {{$guid}} and {{$timestamp}}.
type MockRoute struct {
	ID          string     `json:"id"`
	Enabled     bool       `json:"enabled"`
	Method      string     `json:"method"` // "*" matches any
	Path        string     `json:"path"`
	Status      int        `json:"status"`
	Headers     []KeyValue `json:"headers"`
	Body        string     `json:"body"`
	DelayMs     int        `json:"delayMs"`
	Description string     `json:"description,omitempty"`
}

// MockConfig is the persisted configuration of the mock server.
type MockConfig struct {
	Port   int         `json:"port"`
	CORS   bool        `json:"cors"`
	Routes []MockRoute `json:"routes"`
}

// MockStatus reports whether the mock server is running.
type MockStatus struct {
	Running bool   `json:"running"`
	Port    int    `json:"port"`
	URL     string `json:"url"`
	Error   string `json:"error,omitempty"`
}

// MockLog is one request received by the mock server.
type MockLog struct {
	Time    int64  `json:"time"` // unix ms
	Method  string `json:"method"`
	Path    string `json:"path"`
	Query   string `json:"query"`
	Status  int    `json:"status"`
	RouteID string `json:"routeId,omitempty"`
	Body    string `json:"body"`
}

// StreamEvent is emitted for WebSocket and SSE sessions on the
// "stream:event" channel.
type StreamEvent struct {
	ID        string `json:"id"`
	Protocol  string `json:"protocol"` // "ws" or "sse"
	Type      string `json:"type"`     // open, message, close, error
	Direction string `json:"direction,omitempty"`
	Event     string `json:"event,omitempty"`
	Data      string `json:"data,omitempty"`
	Binary    bool   `json:"binary,omitempty"`
	LastID    string `json:"lastId,omitempty"`
	Error     string `json:"error,omitempty"`
	Time      int64  `json:"time"` // unix ms
}

// ResolvedVariable is one variable visible to a request, with its origin.
type ResolvedVariable struct {
	Key    string `json:"key"`
	Value  string `json:"value"`
	Source string `json:"source"` // global, collection or environment
	Secret bool   `json:"secret"`
}
