// Package jsonpath evaluates a small, predictable subset of JSONPath on
// decoded JSON (map[string]any, []any, float64, string, bool, nil).
//
// Supported: $, .key, ['key'], ["key"], [0], [-1], .* and [*], plus a
// pseudo property .length on arrays and strings.
package jsonpath

import (
	"encoding/json"
	"errors"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	segKey = iota
	segIndex
	segWild
)

type seg struct {
	kind  int
	key   string
	index int
}

// Get returns the value at path. When the path contains a wildcard the result
// is a []any of all matches. The boolean is false when nothing matched.
func Get(doc any, path string) (any, bool) {
	segs, err := parse(path)
	if err != nil {
		return nil, false
	}
	nodes := []any{doc}
	multi := false
	for _, s := range segs {
		var next []any
		for _, n := range nodes {
			switch s.kind {
			case segKey:
				switch t := n.(type) {
				case map[string]any:
					if v, ok := t[s.key]; ok {
						next = append(next, v)
					}
				case []any:
					if s.key == "length" {
						next = append(next, float64(len(t)))
					}
				case string:
					if s.key == "length" {
						next = append(next, float64(utf8.RuneCountInString(t)))
					}
				}
			case segIndex:
				if arr, ok := n.([]any); ok {
					i := s.index
					if i < 0 {
						i += len(arr)
					}
					if i >= 0 && i < len(arr) {
						next = append(next, arr[i])
					}
				}
			case segWild:
				multi = true
				switch t := n.(type) {
				case []any:
					next = append(next, t...)
				case map[string]any:
					keys := make([]string, 0, len(t))
					for k := range t {
						keys = append(keys, k)
					}
					sort.Strings(keys)
					for _, k := range keys {
						next = append(next, t[k])
					}
				}
			}
		}
		nodes = next
		if len(nodes) == 0 && !multi {
			return nil, false
		}
	}
	if multi {
		if nodes == nil {
			nodes = []any{}
		}
		return nodes, true
	}
	if len(nodes) == 0 {
		return nil, false
	}
	return nodes[0], true
}

// ToString renders a decoded JSON value the way assertions and variable
// captures need it: strings as is, numbers without exponent, the rest as JSON.
func ToString(v any) string {
	switch t := v.(type) {
	case nil:
		return "null"
	case string:
		return t
	case bool:
		return strconv.FormatBool(t)
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	default:
		b, err := json.Marshal(t)
		if err != nil {
			return ""
		}
		return string(b)
	}
}

// TypeName returns the JSON type name of a decoded value.
func TypeName(v any) string {
	switch v.(type) {
	case nil:
		return "null"
	case string:
		return "string"
	case bool:
		return "boolean"
	case float64:
		return "number"
	case []any:
		return "array"
	case map[string]any:
		return "object"
	}
	return "unknown"
}

func parse(p string) ([]seg, error) {
	p = strings.TrimPrefix(strings.TrimSpace(p), "$")
	var out []seg
	i := 0
	for i < len(p) {
		switch p[i] {
		case '.':
			i++
			if i < len(p) && p[i] == '.' {
				return nil, errors.New("recursive descent is not supported")
			}
			j := i
			for j < len(p) && p[j] != '.' && p[j] != '[' {
				j++
			}
			name := p[i:j]
			if name == "" {
				return nil, errors.New("empty key")
			}
			if name == "*" {
				out = append(out, seg{kind: segWild})
			} else {
				out = append(out, seg{kind: segKey, key: name})
			}
			i = j
		case '[':
			end := strings.IndexByte(p[i:], ']')
			if end < 0 {
				return nil, errors.New("unclosed bracket")
			}
			inner := strings.TrimSpace(p[i+1 : i+end])
			i += end + 1
			switch {
			case inner == "*":
				out = append(out, seg{kind: segWild})
			case len(inner) >= 2 && (inner[0] == '\'' || inner[0] == '"') && inner[len(inner)-1] == inner[0]:
				out = append(out, seg{kind: segKey, key: inner[1 : len(inner)-1]})
			default:
				n, err := strconv.Atoi(inner)
				if err != nil {
					return nil, errors.New("bad index")
				}
				out = append(out, seg{kind: segIndex, index: n})
			}
		default:
			j := i
			for j < len(p) && p[j] != '.' && p[j] != '[' {
				j++
			}
			out = append(out, seg{kind: segKey, key: p[i:j]})
			i = j
		}
	}
	return out, nil
}
