package remoteruns

import (
	"testing"

	"volley/backend/models"
)

func TestAddListDeleteAndCap(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < Limit+5; i++ {
		if _, err := s.Add(models.RemoteRun{Method: "GET", URL: "https://x.test"}); err != nil {
			t.Fatal(err)
		}
	}
	list := s.List()
	if len(list) != Limit {
		t.Fatalf("kept %d", len(list))
	}
	if err := s.Delete(list[0].ID); err != nil {
		t.Fatal(err)
	}
	if len(s.List()) != Limit-1 {
		t.Fatal("delete failed")
	}
	again, _ := Open(dir)
	if len(again.List()) != Limit-1 {
		t.Fatal("not persisted")
	}
}

func TestMergePrefersNewer(t *testing.T) {
	s, _ := Open(t.TempDir())
	a, _ := s.Add(models.RemoteRun{URL: "old"})
	n, err := s.Merge([]models.RemoteRun{
		{ID: a.ID, URL: "older", UpdatedAt: a.UpdatedAt - 10, Time: a.Time},
		{ID: "x1", URL: "new", UpdatedAt: 5, Time: 1},
	})
	if err != nil || n != 1 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	n, _ = s.Merge([]models.RemoteRun{{ID: a.ID, URL: "newer", UpdatedAt: a.UpdatedAt + 10, Time: a.Time}})
	if n != 1 {
		t.Fatalf("n=%d", n)
	}
	got := map[string]string{}
	for _, r := range s.List() {
		got[r.ID] = r.URL
	}
	if got[a.ID] != "newer" || got["x1"] != "new" {
		t.Fatalf("%v", got)
	}
	if len(s.Since(a.UpdatedAt)) != 1 {
		t.Fatal("Since")
	}
}
