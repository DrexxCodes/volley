package wire

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"

	"volley/backend/models"
)

// Message types.
const (
	THello = "hello" // agent to relay: token, wanted name, rules
	TReady = "ready" // relay to agent: the tunnel is live
	TRules = "rules" // agent to relay: replace the rules
	TReq   = "req"   // relay to agent: a request to forward
	TRes   = "res"   // agent to relay: the answer
	TLog   = "log"   // relay to agent: a request the relay stopped
	TError = "error" // relay to agent: refusal or shutdown notice
	TPing  = "ping"
	TPong  = "pong"
)

// Error codes sent with TError.
const (
	CodeAuth      = "auth"
	CodeSuspended = "suspended"
	CodePlan      = "plan"
	CodeName      = "name"
	CodeLimit     = "limit"
	CodeSession   = "session"
	CodeIdle      = "idle"
	CodeDisabled  = "disabled"
	CodeReplaced  = "replaced"
	CodeProtocol  = "protocol"
)

// Msg is the one envelope used by every message. Fields that do not apply to
// a type stay empty and are omitted from the JSON.
type Msg struct {
	T  string `json:"t"`
	ID string `json:"id,omitempty"`

	// hello
	Token   string `json:"token,omitempty"`
	Name    string `json:"name,omitempty"`
	Version string `json:"version,omitempty"`

	// hello and rules
	Rules *models.TunnelRules `json:"rules,omitempty"`

	// ready
	URL      string             `json:"url,omitempty"`
	Email    string             `json:"email,omitempty"`
	PlanSlug string             `json:"planSlug,omitempty"`
	PlanName string             `json:"planName,omitempty"`
	Limits   *models.PlanLimits `json:"limits,omitempty"`

	// req, res and log
	Method   string              `json:"method,omitempty"`
	Path     string              `json:"path,omitempty"`
	Headers  map[string][]string `json:"headers,omitempty"`
	Body     []byte              `json:"body,omitempty"`
	RemoteIP string              `json:"remoteIp,omitempty"`
	Status   int                 `json:"status,omitempty"`

	// error and log
	Code    string `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
	Fatal   bool   `json:"fatal,omitempty"`
}

// Encode marshals a message.
func Encode(m *Msg) ([]byte, error) { return json.Marshal(m) }

// Decode parses a message.
func Decode(b []byte) (*Msg, error) {
	var m Msg
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

// Send encodes and writes a message.
func (c *Conn) Send(m *Msg) error {
	b, err := Encode(m)
	if err != nil {
		return err
	}
	return c.WriteText(b)
}

// Recv reads and decodes the next message.
func (c *Conn) Recv() (*Msg, error) {
	b, err := c.ReadMessage()
	if err != nil {
		return nil, err
	}
	return Decode(b)
}

// NewID returns a random request id.
func NewID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// HopByHop lists headers a proxy must not forward.
var HopByHop = map[string]bool{
	"connection": true, "keep-alive": true, "proxy-authenticate": true, "proxy-authorization": true,
	"te": true, "trailer": true, "transfer-encoding": true, "upgrade": true,
}
