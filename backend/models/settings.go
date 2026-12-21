package models

// ProxySettings configures outgoing proxying. Mode is none, system or custom.
type ProxySettings struct {
	Mode string `json:"mode"`
	URL  string `json:"url"`
}

// Settings are the global application settings.
type Settings struct {
	Theme             string        `json:"theme"` // system, light or dark
	TimeoutMs         int           `json:"timeoutMs"`
	FollowRedirects   bool          `json:"followRedirects"`
	MaxRedirects      int           `json:"maxRedirects"`
	VerifyTLS         bool          `json:"verifyTls"`
	Proxy             ProxySettings `json:"proxy"`
	CACertPath        string        `json:"caCertPath"`
	ClientCertPath    string        `json:"clientCertPath"`
	ClientKeyPath     string        `json:"clientKeyPath"`
	MaxResponseMB     int           `json:"maxResponseMb"`
	UseCookieJar      bool          `json:"useCookieJar"`
	UserAgent         string        `json:"userAgent"`
	WorkspaceDir      string        `json:"workspaceDir"`
	HistoryLimit      int           `json:"historyLimit"`
	ActiveEnvironment string        `json:"activeEnvironment"`
	LayoutVertical    bool          `json:"layoutVertical"` // response below the request when true
	FontSize          int           `json:"fontSize"`
}

// DefaultSettings returns the factory defaults.
func DefaultSettings(workspaceDir string) Settings {
	return Settings{
		Theme:           "dark",
		TimeoutMs:       30000,
		FollowRedirects: true,
		MaxRedirects:    10,
		VerifyTLS:       true,
		Proxy:           ProxySettings{Mode: "system"},
		MaxResponseMB:   50,
		UseCookieJar:    true,
		UserAgent:       "Volley/0.1",
		WorkspaceDir:    workspaceDir,
		HistoryLimit:    200,
		LayoutVertical:  true,
		FontSize:        13,
	}
}
