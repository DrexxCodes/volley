// Package assertions evaluates declarative response checks (status, headers,
// body, JSON path, time, size) into test results.
package assertions

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"volley/backend/jsonpath"
	"volley/backend/models"
)

type actual struct {
	str    string
	num    float64
	isNum  bool
	exists bool
	value  any // decoded JSON value for the json target
	kind   string
}

// Evaluate runs every enabled assertion against resp.
func Evaluate(list []models.Assertion, resp *models.Response) []models.TestResult {
	out := []models.TestResult{}
	var doc any
	var docErr error
	docParsed := false
	parseDoc := func() (any, error) {
		if !docParsed {
			docParsed = true
			if resp.BodyEncoding == "base64" {
				docErr = fmt.Errorf("body is binary")
			} else {
				docErr = json.Unmarshal([]byte(resp.Body), &doc)
			}
		}
		return doc, docErr
	}
	for _, a := range list {
		if !a.Enabled {
			continue
		}
		res := models.TestResult{Name: title(a), Source: "assertion"}
		got, err := collect(a, resp, parseDoc)
		if err != nil {
			res.Message = err.Error()
			out = append(out, res)
			continue
		}
		ok, msg := compare(a, got)
		res.Passed, res.Message = ok, msg
		out = append(out, res)
	}
	return out
}

func collect(a models.Assertion, resp *models.Response, parseDoc func() (any, error)) (actual, error) {
	switch a.Target {
	case "status":
		return numeric(float64(resp.Status)), nil
	case "time":
		return numeric(resp.Timing.Total), nil
	case "size":
		return numeric(float64(resp.Size)), nil
	case "header":
		for _, h := range resp.Headers {
			if strings.EqualFold(h.Key, strings.TrimSpace(a.Property)) {
				return actual{str: h.Value, exists: true, kind: "string"}, nil
			}
		}
		return actual{}, nil
	case "body":
		if resp.BodyEncoding == "base64" {
			return actual{exists: true, kind: "string"}, nil
		}
		return actual{str: resp.Body, exists: true, kind: "string"}, nil
	case "json":
		doc, err := parseDoc()
		if err != nil {
			return actual{}, fmt.Errorf("response body is not valid JSON")
		}
		v, ok := jsonpath.Get(doc, a.Property)
		if !ok {
			return actual{}, nil
		}
		g := actual{str: jsonpath.ToString(v), exists: true, value: v, kind: jsonpath.TypeName(v)}
		if f, isF := v.(float64); isF {
			g.num, g.isNum = f, true
		}
		return g, nil
	}
	return actual{}, fmt.Errorf("unknown assertion target %q", a.Target)
}

func numeric(f float64) actual {
	return actual{str: strconv.FormatFloat(f, 'f', -1, 64), num: f, isNum: true, exists: true, kind: "number"}
}

func compare(a models.Assertion, got actual) (bool, string) {
	exp := a.Expected
	fail := func(format string, args ...any) (bool, string) { return false, fmt.Sprintf(format, args...) }
	show := got.str
	if !got.exists {
		show = "(missing)"
	} else if len(show) > 120 {
		show = show[:120] + "..."
	}
	switch a.Operator {
	case "exists":
		if got.exists {
			return true, ""
		}
		return fail("expected a value but it is missing")
	case "notExists":
		if !got.exists {
			return true, ""
		}
		return fail("expected no value but found %s", show)
	}
	if !got.exists {
		return fail("value is missing")
	}
	switch a.Operator {
	case "equals", "notEquals":
		eq := got.str == exp
		if !eq && got.isNum {
			if f, err := strconv.ParseFloat(strings.TrimSpace(exp), 64); err == nil {
				eq = f == got.num
			}
		}
		if (a.Operator == "equals") == eq {
			return true, ""
		}
		return fail("got %s", show)
	case "contains", "notContains":
		has := strings.Contains(got.str, exp)
		if arr, ok := got.value.([]any); ok {
			has = false
			for _, el := range arr {
				if jsonpath.ToString(el) == exp {
					has = true
					break
				}
			}
		}
		if (a.Operator == "contains") == has {
			return true, ""
		}
		return fail("got %s", show)
	case "matches":
		re, err := regexp.Compile(exp)
		if err != nil {
			return fail("invalid regular expression: %v", err)
		}
		if re.MatchString(got.str) {
			return true, ""
		}
		return fail("got %s", show)
	case "type":
		if got.kind == strings.ToLower(strings.TrimSpace(exp)) {
			return true, ""
		}
		return fail("type is %s", got.kind)
	case "gt", "gte", "lt", "lte":
		n := got.num
		if !got.isNum {
			f, err := strconv.ParseFloat(strings.TrimSpace(got.str), 64)
			if err != nil {
				return fail("%s is not a number", show)
			}
			n = f
		}
		want, err := strconv.ParseFloat(strings.TrimSpace(exp), 64)
		if err != nil {
			return fail("expected value %q is not a number", exp)
		}
		var ok bool
		switch a.Operator {
		case "gt":
			ok = n > want
		case "gte":
			ok = n >= want
		case "lt":
			ok = n < want
		default:
			ok = n <= want
		}
		if ok {
			return true, ""
		}
		return fail("got %s", show)
	}
	return fail("unknown operator %q", a.Operator)
}

var opWords = map[string]string{
	"equals": "equals", "notEquals": "does not equal", "contains": "contains",
	"notContains": "does not contain", "matches": "matches", "exists": "exists",
	"notExists": "does not exist", "gt": ">", "gte": ">=", "lt": "<", "lte": "<=", "type": "has type",
}

func title(a models.Assertion) string {
	subject := a.Target
	switch a.Target {
	case "header":
		subject = "header " + a.Property
	case "json":
		subject = "json " + a.Property
	case "time":
		subject = "response time (ms)"
	case "size":
		subject = "response size (bytes)"
	}
	op := opWords[a.Operator]
	if op == "" {
		op = a.Operator
	}
	if a.Operator == "exists" || a.Operator == "notExists" {
		return subject + " " + op
	}
	return subject + " " + op + " " + a.Expected
}
