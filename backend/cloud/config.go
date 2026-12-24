package cloud

import (
	"os"
	"path/filepath"
	"sync"

	"volley/backend/fsutil"
	"volley/backend/models"
)

// Default endpoints of the hosted Volley cloud.
const (
	DefaultBaseURL  = "https://app.volley.net"
	DefaultRelayURL = "wss://connect.volley.net/_volley/agent"
)

// state is what is kept in cloud.json. The device token is a secret, so the
// file is written with owner-only permissions and lives in the config folder,
// never in a workspace that may be shared through git.
type state struct {
	BaseURL     string            `json:"baseUrl"`
	RelayURL    string            `json:"relayUrl"`
	Token       string            `json:"token"`
	Email       string            `json:"email"`
	PlanSlug    string            `json:"planSlug"`
	PlanName    string            `json:"planName"`
	Limits      models.PlanLimits `json:"limits"`
	DevAccess   bool              `json:"devAccess"`
	SyncEnabled bool              `json:"syncEnabled"`
	LastSync    int64             `json:"lastSync"`
}

type configStore struct {
	mu   sync.Mutex
	path string
	s    state
}

func openConfig(dir string) (*configStore, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	c := &configStore{path: filepath.Join(dir, "cloud.json")}
	if fsutil.Exists(c.path) {
		_ = fsutil.ReadJSON(c.path, &c.s)
	}
	if c.s.BaseURL == "" {
		c.s.BaseURL = DefaultBaseURL
	}
	if c.s.RelayURL == "" {
		c.s.RelayURL = DefaultRelayURL
	}
	return c, nil
}

func (c *configStore) get() state {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.s
}

// update changes the state and saves it with private permissions.
func (c *configStore) update(f func(*state)) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	f(&c.s)
	if err := fsutil.WriteJSON(c.path, c.s); err != nil {
		return err
	}
	return os.Chmod(c.path, 0o600)
}
