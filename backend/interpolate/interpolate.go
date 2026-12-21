// Package interpolate expands {{variable}} references using layered variable
// sources plus a set of dynamic variables such as {{$guid}}.
package interpolate

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"volley/backend/internal/ids"
	"volley/backend/models"
)

var pattern = regexp.MustCompile(`\{\{\s*([^{}\s][^{}]*?)\s*\}\}`)

const maxDepth = 5

// Resolver looks variables up in layers. Later layers win, so pass them from
// the lowest priority (globals) to the highest (runtime overrides).
type Resolver struct {
	layers  []map[string]string
	missing []string
	seen    map[string]bool
}

// New creates a Resolver. Nil layers are ignored.
func New(layers ...map[string]string) *Resolver {
	r := &Resolver{seen: map[string]bool{}}
	for _, l := range layers {
		if l != nil {
			r.layers = append(r.layers, l)
		}
	}
	return r
}

// Layer builds a lookup layer from table rows (enabled rows with a key only).
func Layer(rows []models.KeyValue) map[string]string {
	m := make(map[string]string, len(rows))
	for _, kv := range rows {
		if kv.Enabled && kv.Key != "" {
			m[kv.Key] = kv.Value
		}
	}
	return m
}

// Lookup resolves one variable name.
func (r *Resolver) Lookup(name string) (string, bool) {
	if strings.HasPrefix(name, "$") {
		return dynamic(name)
	}
	for i := len(r.layers) - 1; i >= 0; i-- {
		if v, ok := r.layers[i][name]; ok {
			return v, true
		}
	}
	return "", false
}

// Set writes into the top layer.
func (r *Resolver) Set(name, value string) {
	if len(r.layers) == 0 {
		r.layers = append(r.layers, map[string]string{})
	}
	r.layers[len(r.layers)-1][name] = value
}

// Unset removes a variable from the top layer.
func (r *Resolver) Unset(name string) {
	if len(r.layers) > 0 {
		delete(r.layers[len(r.layers)-1], name)
	}
}

// Expand replaces every resolvable {{name}} in s. Unknown names are left in
// place and reported by Missing.
func (r *Resolver) Expand(s string) string { return r.expand(s, 0) }

func (r *Resolver) expand(s string, depth int) string {
	if !strings.Contains(s, "{{") {
		return s
	}
	return pattern.ReplaceAllStringFunc(s, func(m string) string {
		name := strings.TrimSpace(m[2 : len(m)-2])
		v, ok := r.Lookup(name)
		if !ok {
			if !r.seen[name] {
				r.seen[name] = true
				r.missing = append(r.missing, name)
			}
			return m
		}
		if depth < maxDepth {
			v = r.expand(v, depth+1)
		}
		return v
	})
}

// Missing returns the names that could not be resolved so far.
func (r *Resolver) Missing() []string {
	out := make([]string, len(r.missing))
	copy(out, r.missing)
	return out
}

// Merged flattens all layers into one map (without dynamic variables).
func (r *Resolver) Merged() map[string]string {
	out := map[string]string{}
	for _, l := range r.layers {
		for k, v := range l {
			out[k] = v
		}
	}
	return out
}

func dynamic(name string) (string, bool) {
	switch name {
	case "$guid", "$uuid", "$randomUUID":
		return ids.UUID(), true
	case "$timestamp":
		return strconv.FormatInt(time.Now().Unix(), 10), true
	case "$timestampMs":
		return strconv.FormatInt(time.Now().UnixMilli(), 10), true
	case "$isoTimestamp":
		return time.Now().UTC().Format(time.RFC3339), true
	case "$randomInt":
		return strconv.Itoa(ids.Intn(1000)), true
	case "$randomString":
		return ids.String(16), true
	case "$randomEmail":
		return strings.ToLower(ids.String(10)) + "@example.com", true
	case "$randomBoolean":
		return strconv.FormatBool(ids.Intn(2) == 1), true
	}
	return "", false
}
