package models

// Node types in the collections tree.
const (
	NodeCollection = "collection"
	NodeFolder     = "folder"
	NodeRequest    = "request"
)

// FolderMeta is the configuration of a collection root or a folder. Headers,
// variables and auth are inherited by everything below.
type FolderMeta struct {
	Name        string     `json:"name"`
	Description string     `json:"description,omitempty"`
	Headers     []KeyValue `json:"headers"`
	Variables   []KeyValue `json:"variables"`
	Auth        Auth       `json:"auth"`
	Seq         int        `json:"seq,omitempty"`
}

// Normalize fills defaults.
func (m *FolderMeta) Normalize() {
	if m.Headers == nil {
		m.Headers = []KeyValue{}
	}
	if m.Variables == nil {
		m.Variables = []KeyValue{}
	}
	if m.Auth.Type == "" {
		m.Auth.Type = AuthInherit
	}
}

// TreeNode is one entry of the sidebar tree. Path is the identifier: a slash
// separated path relative to the collections directory.
type TreeNode struct {
	Path     string      `json:"path"`
	Name     string      `json:"name"`
	Type     string      `json:"type"`
	Kind     string      `json:"kind,omitempty"`
	Method   string      `json:"method,omitempty"`
	Children []*TreeNode `json:"children"`
}

// Environment is a named set of variables. ID is the file stem.
type Environment struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Variables []KeyValue `json:"variables"`
}

// Bundle is the portable, in-memory form of a collection. It is the common
// output of every importer and the native single-file export format.
type Bundle struct {
	Format       string        `json:"format,omitempty"` // "volley-collection" on export
	Version      int           `json:"version,omitempty"`
	Name         string        `json:"name"`
	Meta         FolderMeta    `json:"meta"`
	Requests     []Request     `json:"requests"`
	Folders      []Bundle      `json:"folders"`
	Environments []Environment `json:"environments,omitempty"`
}

// HistoryEntry is one sent request. Response bodies are not stored.
type HistoryEntry struct {
	ID         string  `json:"id"`
	Timestamp  int64   `json:"timestamp"` // unix ms
	Request    Request `json:"request"`
	Path       string  `json:"path,omitempty"`
	Status     int     `json:"status"`
	StatusText string  `json:"statusText"`
	TimeMs     float64 `json:"timeMs"`
	Size       int64   `json:"size"`
	Error      string  `json:"error,omitempty"`
}
