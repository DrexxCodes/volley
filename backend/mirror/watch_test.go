package mirror

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Needs capture rights, so it is skipped without them.
func TestWatchRealTraffic(t *testing.T) {
	svc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		_, _ = w.Write([]byte(r.URL.Path + " " + strconv.Itoa(len(b))))
	}))
	defer svc.Close()
	_, p, _ := net.SplitHostPort(svc.Listener.Addr().String())
	port, _ := strconv.Atoi(p)

	// Open a keep-alive connection before watching starts.
	client := &http.Client{Transport: &http.Transport{}}
	get := func(res *http.Response, err error) {
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.ReadAll(res.Body)
		res.Body.Close()
	}
	get(client.Get(svc.URL + "/before"))

	m := New(func(Entry) {})
	if _, err := m.Start(Config{Watch: true, TargetPort: port}); err != nil {
		t.Skip(err)
	}
	defer m.Stop()
	get(client.Get(svc.URL + "/reused"))
	get(http.Post(svc.URL+"/big", "text/plain", strings.NewReader(strings.Repeat("a", 200000))))

	wait := func(n int) []Entry {
		for i := 0; i < 200; i++ {
			l := m.Entries()
			if len(l) >= n && l[n-1].Done {
				return l
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatalf("saw %+v", m.Entries())
		return nil
	}
	wait(2)
	big, _ := m.Entry(2)
	if big.Status != 200 || big.Response.Body != "/big 200000" || big.Request.Size != 200000 {
		t.Fatalf("capture: %d %q %d", big.Status, big.Response.Body, big.Request.Size)
	}
	if _, err := m.Replay(context.Background(), 1, nil); err != nil {
		t.Fatal(err)
	}
	time.Sleep(300 * time.Millisecond)
	if n := len(m.Entries()); n != 3 { // two originals and one replay, no echo
		t.Fatalf("want 3 entries, got %d", n)
	}
}
