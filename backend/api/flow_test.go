package api

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"volley/backend/models"
	"volley/backend/scripting"
)

// Add to cart then checkout: values pass between steps and count as one.
func TestRunLoadFlow(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if r.URL.Path == "/cart" {
			_, _ = w.Write([]byte(`{"cartId":"c-1"}`))
			return
		}
		if string(b) != `{"cart":"c-1"}` || r.Header.Get("X-Ref") == "" {
			w.WriteHeader(400)
		}
	}))
	defer srv.Close()
	s, _ := newService(t)
	s.opts.Scripter = scripting.New()
	res, err := s.RunLoadFlow(models.LoadConfig{Concurrency: 3, TotalRequests: 9, Steps: []models.Request{
		{Name: "Add", Method: "POST", URL: srv.URL + "/cart", PostScript: `volley.env.set("cartId", volley.response.json().cartId)`},
		{Name: "Checkout", Method: "POST", URL: srv.URL + "/checkout",
			Body:      models.Body{Mode: models.BodyJSON, Raw: `{"cart":"{{cartId}}"}`},
			PreScript: `volley.request.headers["X-Ref"] = "ref-" + volley.env.get("iteration")`},
	}}, "t")
	if err != nil || res.Total != 9 || res.Success != 9 || len(res.Steps) != 2 || res.Steps[1].Count != 9 {
		t.Fatalf("%v %+v", err, res)
	}
}
