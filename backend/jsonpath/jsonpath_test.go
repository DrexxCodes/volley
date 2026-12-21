package jsonpath

import (
	"encoding/json"
	"testing"
)

func doc(t *testing.T) any {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(`{"a":{"b":[{"id":1},{"id":2,"name":"x y"}]},"s":"héllo","n":3.5,"t":true,"z":null,"k.dot":1}`), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestGet(t *testing.T) {
	d := doc(t)
	cases := []struct {
		path string
		want string
		ok   bool
	}{
		{"$.a.b[0].id", "1", true},
		{"a.b[1].name", "x y", true},
		{"$.a.b[-1].id", "2", true},
		{"$['a']['b'][0]['id']", "1", true},
		{"$.a.b.length", "2", true},
		{"$.s.length", "5", true},
		{"$.n", "3.5", true},
		{"$.t", "true", true},
		{"$.z", "null", true},
		{"$['k.dot']", "1", true},
		{"$.a.b[*].id", "[1,2]", true},
		{"$.a.missing", "", false},
		{"$.a.b[9]", "", false},
		{"$.s.deeper", "", false},
		{"$..id", "", false},
		{"$.a.b[x]", "", false},
	}
	for _, c := range cases {
		v, ok := Get(d, c.path)
		if ok != c.ok {
			t.Errorf("%s: ok=%v want %v", c.path, ok, c.ok)
			continue
		}
		if ok && ToString(v) != c.want {
			t.Errorf("%s: got %q want %q", c.path, ToString(v), c.want)
		}
	}
	if TypeName(d) != "object" || TypeName([]any{}) != "array" || TypeName(nil) != "null" || TypeName(1.0) != "number" {
		t.Fatal("TypeName")
	}
}
