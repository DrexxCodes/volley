package interpolate

import (
	"regexp"
	"testing"

	"volley/backend/models"
)

func TestLayersAndNesting(t *testing.T) {
	global := Layer([]models.KeyValue{{Key: "host", Value: "global.test", Enabled: true}, {Key: "off", Value: "x", Enabled: false}})
	env := map[string]string{"host": "env.test", "url": "https://{{host}}/{{path}}", "path": "v1"}
	r := New(global, env)
	if got := r.Expand("{{ url }}"); got != "https://env.test/v1" {
		t.Fatalf("nested: %s", got)
	}
	if got := r.Expand("a {{off}} b {{missing}} c {{missing}}"); got != "a {{off}} b {{missing}} c {{missing}}" {
		t.Fatalf("unresolved must stay: %s", got)
	}
	if m := r.Missing(); len(m) != 2 || m[0] != "off" || m[1] != "missing" {
		t.Fatalf("missing: %v", m)
	}
	r.Set("host", "top.test")
	if v, _ := r.Lookup("host"); v != "top.test" {
		t.Fatalf("set: %s", v)
	}
	r.Unset("host")
	if v, _ := r.Lookup("host"); v != "global.test" {
		t.Fatalf("unset should reveal lower layer: %s", v)
	}
}

func TestRecursionIsBounded(t *testing.T) {
	r := New(map[string]string{"a": "{{b}}", "b": "{{a}}"})
	_ = r.Expand("{{a}}") // must terminate
}

func TestDynamicVariables(t *testing.T) {
	r := New()
	uuid := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	if a, b := r.Expand("{{$guid}}"), r.Expand("{{$guid}}"); !uuid.MatchString(a) || a == b {
		t.Fatalf("guid: %s %s", a, b)
	}
	for _, name := range []string{"$timestamp", "$timestampMs", "$isoTimestamp", "$randomInt", "$randomString", "$randomEmail", "$randomBoolean"} {
		if v := r.Expand("{{" + name + "}}"); v == "{{"+name+"}}" || v == "" {
			t.Errorf("%s not expanded: %q", name, v)
		}
	}
	if r.Expand("{{$nope}}") != "{{$nope}}" {
		t.Fatal("unknown dynamic variable must stay")
	}
}
