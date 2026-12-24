package models

// PlanLimits are the customizable limits of one pricing tier. A value of -1
// means unlimited. The JSON names match the `limits` column of the plans table
// in the cloud database, so the two always round trip unchanged.
type PlanLimits struct {
	MaxTunnels        int      `json:"max_tunnels"`         // tunnels online at the same time
	MaxReservedNames  int      `json:"max_reserved_names"`  // custom subdomains a user can keep
	CustomSubdomain   bool     `json:"custom_subdomain"`    // may pick the tunnel name
	RequestsPerMinute int      `json:"requests_per_minute"` // per tunnel
	RequestsPerDay    int      `json:"requests_per_day"`    // per account, UTC day
	BandwidthMBPerDay int      `json:"bandwidth_mb_per_day"`
	MaxBodyMB         int      `json:"max_body_mb"`      // per request or response
	MaxTimeoutSec     int      `json:"max_timeout_sec"`  // longest allowed request timeout
	IdleTimeoutMin    int      `json:"idle_timeout_min"` // close a tunnel with no traffic
	MaxSessionHours   int      `json:"max_session_hours"`
	AccessRules       bool     `json:"access_rules"` // API key, IP allowlist, header rules
	Regions           []string `json:"regions"`      // region slugs, "*" for all
	WorkerRunsPerDay  int      `json:"worker_runs_per_day"`
	WorkerMaxRequests int      `json:"worker_max_requests"` // requests inside one run
	WorkerConcurrency int      `json:"worker_concurrency"`
	DataRetentionDays int      `json:"data_retention_days"`
	CloudSync         bool     `json:"cloud_sync"`
	SyncStorageMB     int      `json:"sync_storage_mb"`
}

// TunnelRules shape the traffic of one tunnel. The relay enforces the gates
// (key, IPs, methods, CORS) and the agent applies the request edits.
type TunnelRules struct {
	APIKeyHeader   string     `json:"apiKeyHeader"` // defaults to X-API-Key
	APIKey         string     `json:"apiKey"`       // empty means no key is required
	AddHeaders     []KeyValue `json:"addHeaders"`
	RemoveHeaders  []string   `json:"removeHeaders"`
	UserAgent      string     `json:"userAgent"` // replaces the caller's User-Agent
	TimeoutSec     int        `json:"timeoutSec"`
	AllowedMethods []string   `json:"allowedMethods"` // empty means all
	AllowedIPs     []string   `json:"allowedIps"`     // IPs or CIDRs, empty means all
	CORS           bool       `json:"cors"`
	HostHeader     string     `json:"hostHeader"` // empty keeps the local host
}

// TunnelConfig is what the UI sends to start a tunnel.
type TunnelConfig struct {
	Port  int         `json:"port"`
	Name  string      `json:"name"` // empty asks for a generated name
	Rules TunnelRules `json:"rules"`
}

// TunnelStatus describes the running tunnel.
type TunnelStatus struct {
	State    string `json:"state"` // idle, connecting, online, reconnecting, error
	Name     string `json:"name"`
	URL      string `json:"url"`
	Port     int    `json:"port"`
	Since    int64  `json:"since"` // unix ms, 0 when offline
	Requests int64  `json:"requests"`
	BytesIn  int64  `json:"bytesIn"`
	BytesOut int64  `json:"bytesOut"`
	Error    string `json:"error,omitempty"`
}

// TunnelLog is one request that crossed the tunnel (bodies are never kept).
type TunnelLog struct {
	Time       int64   `json:"time"` // unix ms
	Method     string  `json:"method"`
	Path       string  `json:"path"`
	Status     int     `json:"status"`
	DurationMs float64 `json:"durationMs"`
	BytesIn    int64   `json:"bytesIn"`
	BytesOut   int64   `json:"bytesOut"`
	RemoteIP   string  `json:"remoteIp"`
	Blocked    bool    `json:"blocked,omitempty"` // stopped at the relay
	Error      string  `json:"error,omitempty"`
}

// CloudStatus is the state of the optional Volley account link.
type CloudStatus struct {
	Linked       bool       `json:"linked"`
	Offline      bool       `json:"offline"` // the cached account is shown
	Email        string     `json:"email"`
	PlanSlug     string     `json:"planSlug"`
	PlanName     string     `json:"planName"`
	Limits       PlanLimits `json:"limits"`
	BaseURL      string     `json:"baseUrl"`
	RelayURL     string     `json:"relayUrl"`
	SyncEnabled  bool       `json:"syncEnabled"`
	LastSync     int64      `json:"lastSync"` // unix ms
	DevAccess    bool       `json:"devAccess"`
	Error        string     `json:"error,omitempty"`
	LinkInFlight bool       `json:"linkInFlight"`
}

// CloudSettings are the endpoints and options the user can change.
type CloudSettings struct {
	BaseURL     string `json:"baseUrl"`
	RelayURL    string `json:"relayUrl"`
	SyncEnabled bool   `json:"syncEnabled"`
}

// LinkSession is shown while the user approves the device in the browser.
type LinkSession struct {
	UserCode  string `json:"userCode"`
	VerifyURL string `json:"verifyUrl"`
	ExpiresIn int    `json:"expiresIn"` // seconds
}

// Region is a place a remote worker runs.
type Region struct {
	Slug    string `json:"slug"`
	Name    string `json:"name"`
	Country string `json:"country"`
	Allowed bool   `json:"allowed"` // the current plan includes it
	IsDev   bool   `json:"isDev"`
	Online  bool   `json:"online"`
}

// RemoteRunConfig asks workers to send the current request from some regions.
type RemoteRunConfig struct {
	Regions     []string `json:"regions"`
	Repeat      int      `json:"repeat"`
	Concurrency int      `json:"concurrency"`
}

// RemoteTiming is the latency breakdown of one remote request, in ms.
type RemoteTiming struct {
	DNS     float64 `json:"dns"`
	Connect float64 `json:"connect"`
	TLS     float64 `json:"tls"`
	TTFB    float64 `json:"ttfb"`
	Total   float64 `json:"total"`
}

// RemoteRegionResult is the outcome of one region.
type RemoteRegionResult struct {
	Region     string         `json:"region"`
	Status     int            `json:"status"`
	Error      string         `json:"error,omitempty"`
	RemoteIP   string         `json:"remoteIp"`
	Samples    []RemoteTiming `json:"samples"`
	MinMs      float64        `json:"minMs"`
	AvgMs      float64        `json:"avgMs"`
	P95Ms      float64        `json:"p95Ms"`
	MaxMs      float64        `json:"maxMs"`
	Failures   int            `json:"failures"`
	Headers    []KeyValue     `json:"headers"`
	Body       string         `json:"body"` // first response, trimmed
	BodyCutOff bool           `json:"bodyCutOff"`
}

// RemoteRun is a saved remote test, kept locally and synced to the cloud.
type RemoteRun struct {
	ID        string               `json:"id"`
	Time      int64                `json:"time"`
	Method    string               `json:"method"`
	URL       string               `json:"url"`
	Results   []RemoteRegionResult `json:"results"`
	UpdatedAt int64                `json:"updatedAt"`
}

// SyncResult reports one sync round.
type SyncResult struct {
	Pushed   int   `json:"pushed"`
	Pulled   int   `json:"pulled"`
	At       int64 `json:"at"`
	Capped   bool  `json:"capped"` // some items were skipped by the plan storage cap
	Disabled bool  `json:"disabled"`
}
