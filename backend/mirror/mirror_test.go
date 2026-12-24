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

func freePort(t *testing.T) int {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

func TestMirrorReplayStop(t *testing.T) {
	svc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		w.WriteHeader(201)
		_, _ = w.Write(append([]byte(r.URL.RequestURI()+" "), b...))
	}))
	defer svc.Close()
	_, p, _ := net.SplitHostPort(svc.Listener.Addr().String())
	target, _ := strconv.Atoi(p)

	m := New(func(Entry) {})
	st, err := m.Start(Config{TargetHost: "127.0.0.1", TargetPort: target, ListenPort: freePort(t)})
	if err != nil {
		t.Fatal(err)
	}
	res, err := http.Post(st.URLs[0]+"/a?x=1", "text/plain", strings.NewReader("hi"))
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.ReadAll(res.Body)
	res.Body.Close()
	for i := 0; i < 100 && !m.Entries()[0].Done; i++ {
		time.Sleep(10 * time.Millisecond)
	}
	got, _ := m.Entry(1)
	if got.Status != 201 || got.Request.Body != "hi" || got.Response.Body != "/a?x=1 hi" {
		t.Fatalf("capture: %+v", got)
	}
	again, err := m.Replay(context.Background(), 1, nil)
	if err != nil || again.Response.Body != got.Response.Body || again.ReplayOf != 1 {
		t.Fatalf("replay: %v %+v", err, again)
	}
	edited, err := m.Replay(context.Background(), 1, &Edit{Method: "put", URI: "/b", Body: "changed"})
	if err != nil || edited.Method != "PUT" || edited.Response.Body != "/b changed" || edited.Request.Body != "changed" {
		t.Fatalf("edited replay: %v %+v", err, edited)
	}
	m.Stop()
	if _, err := http.Get(st.URLs[0]); err == nil {
		t.Fatal("port still open after Stop")
	}
}

func TestRejectsBadTargets(t *testing.T) {
	m := New(func(Entry) {})
	for _, c := range []Config{
		{TargetHost: "8.8.8.8", TargetPort: 80, ListenPort: 9000},
		{TargetHost: "localhost", TargetPort: 9000, ListenPort: 9000},
		{TargetHost: "http://x", TargetPort: 80, ListenPort: 9000},
	} {
		if _, err := m.Start(c); err == nil {
			t.Errorf("accepted %+v", c)
		}
	}
}
