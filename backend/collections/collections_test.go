package collections

import (
	"os"
	"path/filepath"
	"testing"

	"volley/backend/models"
)

func req(name, method, url string) models.Request {
	return models.Request{Name: name, Method: method, URL: url}
}

func TestLifecycle(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	col, err := s.CreateCollection("My API")
	if err != nil || col.Path != "my-api" || col.Type != models.NodeCollection {
		t.Fatalf("collection: %+v %v", col, err)
	}
	col2, _ := s.CreateCollection("My API")
	if col2.Path != "my-api-2" {
		t.Fatalf("unique collection path: %s", col2.Path)
	}
	users, err := s.CreateFolder(col.Path, "Users")
	if err != nil || users.Path != "my-api/users" {
		t.Fatalf("folder: %+v %v", users, err)
	}
	r1, err := s.CreateRequest(users.Path, req("Get user", "GET", "http://x/1"))
	if err != nil || r1.Path != "my-api/users/get-user.request.json" {
		t.Fatalf("request: %+v %v", r1, err)
	}
	r2, _ := s.CreateRequest(col.Path, req("Health", "GET", "http://x/health"))

	tree, _ := s.List()
	if len(tree) != 2 || len(tree[0].Children) != 2 {
		t.Fatalf("tree: %+v", tree)
	}
	if tree[0].Children[0].Type != models.NodeFolder || tree[0].Children[1].Path != r2.Path {
		t.Fatalf("folders must sort before requests: %+v", tree[0].Children)
	}

	// Inheritance chain and metadata.
	if err := s.SaveFolderMeta(col.Path, models.FolderMeta{
		Headers: []models.KeyValue{{Key: "X-A", Value: "1", Enabled: true}},
		Auth:    models.Auth{Type: models.AuthBearer, Token: "t"},
	}); err != nil {
		t.Fatal(err)
	}
	chain := s.Chain(r1.Path)
	if len(chain) != 2 || chain[0].Name != "My API" || chain[0].Auth.Token != "t" || chain[1].Name != "Users" {
		t.Fatalf("chain: %+v", chain)
	}

	// Save keeps the path, id and position.
	got, _ := s.GetRequest(r1.Path)
	got.URL = "http://x/2"
	if _, err := s.SaveRequest(r1.Path, got); err != nil {
		t.Fatal(err)
	}
	again, _ := s.GetRequest(r1.Path)
	if again.URL != "http://x/2" || again.ID != got.ID || again.ID == "" {
		t.Fatalf("save: %+v", again)
	}

	// Rename moves the file.
	rn, err := s.RenameNode(r1.Path, "Fetch user")
	if err != nil || rn.Path != "my-api/users/fetch-user.request.json" || rn.Name != "Fetch user" {
		t.Fatalf("rename: %+v %v", rn, err)
	}
	if _, err := s.GetRequest(r1.Path); err == nil {
		t.Fatal("old file should be gone")
	}
	rf, err := s.RenameNode(users.Path, "People")
	if err != nil || rf.Path != "my-api/people" || len(rf.Children) != 1 {
		t.Fatalf("rename folder: %+v %v", rf, err)
	}

	// Duplicate and move.
	dup, err := s.DuplicateNode(rf.Path)
	if err != nil || dup.Name != "People copy" || len(dup.Children) != 1 {
		t.Fatalf("duplicate: %+v %v", dup, err)
	}
	moved, err := s.MoveNode(r2.Path, rf.Path)
	if err != nil || moved.Path != "my-api/people/health.request.json" {
		t.Fatalf("move: %+v %v", moved, err)
	}
	if _, err := s.MoveNode(rf.Path, rf.Path+"/x"); err == nil {
		t.Fatal("moving into itself must fail")
	}

	items, err := s.Flatten(col.Path)
	if err != nil || len(items) != 3 {
		t.Fatalf("flatten: %d %v", len(items), err)
	}

	if err := s.DeleteNode(dup.Path); err != nil {
		t.Fatal(err)
	}
	items, _ = s.Flatten(col.Path)
	if len(items) != 2 {
		t.Fatalf("after delete: %d", len(items))
	}
}

func TestBundleRoundTripAndSafety(t *testing.T) {
	s, _ := Open(t.TempDir())
	col, _ := s.CreateCollection("Src")
	f, _ := s.CreateFolder(col.Path, "F")
	_, _ = s.CreateRequest(f.Path, req("A", "POST", "http://a"))
	_, _ = s.CreateRequest(col.Path, req("B", "GET", "http://b"))

	b, err := s.Bundle(col.Path)
	if err != nil || len(b.Folders) != 1 || len(b.Requests) != 1 || b.Format != "volley-collection" {
		t.Fatalf("bundle: %+v %v", b, err)
	}
	path, n, err := s.ImportBundle(b)
	if err != nil || n != 2 || path == col.Path {
		t.Fatalf("import: %s %d %v", path, n, err)
	}
	items, _ := s.Flatten(path)
	if len(items) != 2 {
		t.Fatalf("imported items: %d", len(items))
	}

	for _, bad := range []string{"../etc", "a/../../x", "/abs"} {
		if _, err := s.GetFolderMeta(bad); err == nil {
			t.Fatalf("path %q should be rejected", bad)
		}
	}
	if err := s.DeleteNode(""); err == nil {
		t.Fatal("empty path delete must fail")
	}
	// A stray directory without metadata is not a collection.
	_ = os.MkdirAll(filepath.Join(s.Root(), "junk"), 0o755)
	tree, _ := s.List()
	for _, n := range tree {
		if n.Path == "junk" {
			t.Fatal("junk dir listed")
		}
	}
}
