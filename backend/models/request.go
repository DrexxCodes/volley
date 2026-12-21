// Package models holds the data types shared by every Volley module.
// Nothing in here performs I/O. Types carry JSON tags because they cross the
// Wails bridge to the React UI and are also persisted to disk.
package models

// Request kinds.
const (
	KindHTTP      = "http"
	KindWebSocket = "websocket"
	KindSSE       = "sse"
)

// Body modes.
const (
	BodyNone       = "none"
	BodyJSON       = "json"
	BodyText       = "text"
	BodyXML        = "xml"
	BodyHTML       = "html"
	BodyURLEncoded = "form-urlencoded"
	BodyMultipart  = "multipart"
	BodyBinary     = "binary"
	BodyGraphQL    = "graphql"
)

// Auth types.
const (
	AuthInherit = "inherit"
	AuthNone    = "none"
	AuthBearer  = "bearer"
	AuthBasic   = "basic"
	AuthAPIKey  = "apikey"
	AuthOAuth2  = "oauth2"
)

// KeyValue is a row in a params, headers or variables table.
type KeyValue struct {
	Key         string `json:"key"`
	Value       string `json:"value"`
	Enabled     bool   `json:"enabled"`
	Description string `json:"description,omitempty"`
	Secret      bool   `json:"secret,omitempty"`
}

// FormField is a row of a multipart body. Type is "text" or "file".
type FormField struct {
	Key     string `json:"key"`
	Value   string `json:"value"`
	Type    string `json:"type"`
	Enabled bool   `json:"enabled"`
}

// GraphQLBody is the editable form of a GraphQL request body.
type GraphQLBody struct {
	Query         string `json:"query"`
	Variables     string `json:"variables"`
	OperationName string `json:"operationName,omitempty"`
}

// Body describes the payload of a request.
type Body struct {
	Mode     string       `json:"mode"`
	Raw      string       `json:"raw"`
	Form     []FormField  `json:"form"`
	FilePath string       `json:"filePath,omitempty"`
	GraphQL  *GraphQLBody `json:"graphql,omitempty"`
}

// OAuth2 holds both the configuration and the cached token of an OAuth2 flow.
// GrantType is client_credentials, password or authorization_code.
type OAuth2 struct {
	GrantType    string `json:"grantType"`
	AuthURL      string `json:"authUrl,omitempty"`
	TokenURL     string `json:"tokenUrl"`
	ClientID     string `json:"clientId"`
	ClientSecret string `json:"clientSecret"`
	Scope        string `json:"scope,omitempty"`
	Username     string `json:"username,omitempty"`
	Password     string `json:"password,omitempty"`
	RedirectPort int    `json:"redirectPort,omitempty"`
	UsePKCE      bool   `json:"usePkce,omitempty"`
	ClientAuth   string `json:"clientAuth,omitempty"` // "basic" or "body"
	HeaderPrefix string `json:"headerPrefix,omitempty"`
	AccessToken  string `json:"accessToken,omitempty"`
	RefreshToken string `json:"refreshToken,omitempty"`
	TokenType    string `json:"tokenType,omitempty"`
	ExpiresAt    int64  `json:"expiresAt,omitempty"` // unix seconds, 0 = unknown
}

// Auth is the authentication setup of a request, folder or collection.
type Auth struct {
	Type     string  `json:"type"`
	Token    string  `json:"token,omitempty"`
	Username string  `json:"username,omitempty"`
	Password string  `json:"password,omitempty"`
	KeyName  string  `json:"keyName,omitempty"`
	KeyValue string  `json:"keyValue,omitempty"`
	KeyIn    string  `json:"keyIn,omitempty"` // "header" or "query"
	OAuth2   *OAuth2 `json:"oauth2,omitempty"`
}

// RequestSettings holds per-request overrides. A nil field means "use the
// global setting".
type RequestSettings struct {
	TimeoutMs       *int  `json:"timeoutMs,omitempty"`
	FollowRedirects *bool `json:"followRedirects,omitempty"`
	MaxRedirects    *int  `json:"maxRedirects,omitempty"`
	VerifyTLS       *bool `json:"verifyTls,omitempty"`
}

// Assertion is a declarative check evaluated against a response.
//
// Targets:   status, header, body, json, time, size
// Operators: equals, notEquals, contains, notContains, matches, exists,
//
//	notExists, gt, gte, lt, lte, type
type Assertion struct {
	ID       string `json:"id"`
	Enabled  bool   `json:"enabled"`
	Target   string `json:"target"`
	Property string `json:"property"`
	Operator string `json:"operator"`
	Expected string `json:"expected"`
}

// Capture extracts a value from a response into an environment variable.
// Source is json (Path is a JSON path), header (Path is a header name) or
// regex (Path is a pattern, first group is used).
type Capture struct {
	ID       string `json:"id"`
	Enabled  bool   `json:"enabled"`
	Variable string `json:"variable"`
	Source   string `json:"source"`
	Path     string `json:"path"`
}

// Request is one saved or in-flight request.
//
// URL is authoritative and always carries the full query string. Params is a
// mirror of the query for the UI table and is never read by the engine.
type Request struct {
	ID         string          `json:"id"`
	Kind       string          `json:"kind"`
	Name       string          `json:"name"`
	Method     string          `json:"method"`
	URL        string          `json:"url"`
	Params     []KeyValue      `json:"params"`
	Headers    []KeyValue      `json:"headers"`
	Body       Body            `json:"body"`
	Auth       Auth            `json:"auth"`
	Settings   RequestSettings `json:"settings"`
	PreScript  string          `json:"preScript,omitempty"`
	PostScript string          `json:"postScript,omitempty"`
	Assertions []Assertion     `json:"assertions"`
	Captures   []Capture       `json:"captures"`
	Docs       string          `json:"docs,omitempty"`
	Seq        int             `json:"seq,omitempty"`
}

// Normalize fills defaults and replaces nil slices so JSON never carries null
// arrays to the UI.
func (r *Request) Normalize() {
	if r.Kind == "" {
		r.Kind = KindHTTP
	}
	if r.Method == "" {
		r.Method = "GET"
	}
	if r.Body.Mode == "" {
		r.Body.Mode = BodyNone
	}
	if r.Auth.Type == "" {
		r.Auth.Type = AuthInherit
	}
	if r.Params == nil {
		r.Params = []KeyValue{}
	}
	if r.Headers == nil {
		r.Headers = []KeyValue{}
	}
	if r.Body.Form == nil {
		r.Body.Form = []FormField{}
	}
	if r.Assertions == nil {
		r.Assertions = []Assertion{}
	}
	if r.Captures == nil {
		r.Captures = []Capture{}
	}
}
