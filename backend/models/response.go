package models

// Timing is the latency breakdown of a request in milliseconds. Phases are
// summed across redirect hops.
type Timing struct {
	DNS      float64 `json:"dns"`
	TCP      float64 `json:"tcp"`
	TLS      float64 `json:"tls"`
	Send     float64 `json:"send"`
	Wait     float64 `json:"wait"` // time to first byte after the request was written
	Download float64 `json:"download"`
	Total    float64 `json:"total"`
}

// Cookie is a Set-Cookie header parsed for display.
type Cookie struct {
	Name     string `json:"name"`
	Value    string `json:"value"`
	Domain   string `json:"domain"`
	Path     string `json:"path"`
	Expires  string `json:"expires,omitempty"`
	MaxAge   int    `json:"maxAge,omitempty"`
	Secure   bool   `json:"secure"`
	HTTPOnly bool   `json:"httpOnly"`
	SameSite string `json:"sameSite,omitempty"`
}

// Redirect is one followed redirect hop.
type Redirect struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Status int    `json:"status"`
}

// TLSInfo describes the negotiated TLS session of an HTTPS response.
type TLSInfo struct {
	Version     string   `json:"version"`
	CipherSuite string   `json:"cipherSuite"`
	ServerName  string   `json:"serverName"`
	Protocol    string   `json:"protocol,omitempty"`
	Subject     string   `json:"subject"`
	Issuer      string   `json:"issuer"`
	NotBefore   string   `json:"notBefore"`
	NotAfter    string   `json:"notAfter"`
	DNSNames    []string `json:"dnsNames"`
	ChainLength int      `json:"chainLength"`
}

// SentRequest is what actually went over the wire (after variables, auth and
// default headers were applied).
type SentRequest struct {
	Method   string     `json:"method"`
	URL      string     `json:"url"`
	Headers  []KeyValue `json:"headers"`
	Body     string     `json:"body"`
	BodySize int        `json:"bodySize"`
}

// TestResult is the outcome of one assertion or script test.
type TestResult struct {
	Name    string `json:"name"`
	Passed  bool   `json:"passed"`
	Message string `json:"message,omitempty"`
	Source  string `json:"source"` // "assertion" or "script"
}

// Response is the full result of sending a request.
type Response struct {
	Status       int               `json:"status"`
	StatusText   string            `json:"statusText"`
	Proto        string            `json:"proto"`
	Headers      []KeyValue        `json:"headers"`
	Cookies      []Cookie          `json:"cookies"`
	Body         string            `json:"body"`
	BodyEncoding string            `json:"bodyEncoding"` // "text" or "base64"
	ContentType  string            `json:"contentType"`
	Size         int64             `json:"size"`
	Truncated    bool              `json:"truncated"`
	Timing       Timing            `json:"timing"`
	URL          string            `json:"url"`
	RemoteAddr   string            `json:"remoteAddr,omitempty"`
	ConnReused   bool              `json:"connReused"`
	Redirects    []Redirect        `json:"redirects"`
	TLS          *TLSInfo          `json:"tls,omitempty"`
	Sent         SentRequest       `json:"sent"`
	Error        string            `json:"error,omitempty"`
	ErrorHint    string            `json:"errorHint,omitempty"`
	Cancelled    bool              `json:"cancelled,omitempty"`
	Tests        []TestResult      `json:"tests"`
	Logs         []string          `json:"logs"`
	Unresolved   []string          `json:"unresolved"`
	EnvUpdates   map[string]string `json:"envUpdates,omitempty"`
}

// NewResponse returns a Response with every slice initialised.
func NewResponse() *Response {
	return &Response{
		Headers:    []KeyValue{},
		Cookies:    []Cookie{},
		Redirects:  []Redirect{},
		Tests:      []TestResult{},
		Logs:       []string{},
		Unresolved: []string{},
		Sent:       SentRequest{Headers: []KeyValue{}},
	}
}
