package environments

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"volley/backend/models"
)

func TestSecretsStayOutOfTheSharedFile(t *testing.T) {
	ws := t.TempDir()
	s, err := Open(ws)
	if err != nil {
		t.Fatal(err)
	}
	env, err := s.Save(models.Environment{Name: "Prod API", Variables: []models.KeyValue{
		{Key: "host", Value: "https://api.test", Enabled: true},
		{Key: "apiKey", Value: "s3cr3t-value", Enabled: true, Secret: true},
	}})
	if err != nil || env.ID != "prod-api" {
		t.Fatalf("save: %+v %v", env, err)
	}
	if env.Variables[1].Value != "s3cr3t-value" {
		t.Fatalf("secret should be returned to the caller: %+v", env.Variables)
	}
	shared, _ := os.ReadFile(filepath.Join(ws, "environments", "prod-api.env.json"))
	if strings.Contains(string(shared), "s3cr3t-value") {
		t.Fatalf("secret leaked into the shareable file:\n%s", shared)
	}
	local, _ := os.ReadFile(filepath.Join(ws, "environments", "prod-api.secrets.local.json"))
	if !strings.Contains(string(local), "s3cr3t-value") {
		t.Fatal("secret not stored locally")
	}

	// Reload from disk: the secret is merged back in.
	s2, _ := Open(ws)
	list, _ := s2.List()
	if len(list) != 1 || list[0].Variables[1].Value != "s3cr3t-value" {
		t.Fatalf("reload: %+v", list)
	}

	// Turning the secret flag off removes the local file.
	env.Variables[1].Secret = false
	if _, err := s.Save(env); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(ws, "environments", "prod-api.secrets.local.json")); err == nil {
		t.Fatal("stale secrets file")
	}
}

func TestGlobalsAndDelete(t *testing.T) {
	s, _ := Open(t.TempDir())
	g, err := s.Globals()
	if err != nil || g.ID != GlobalsID || len(g.Variables) != 0 {
		t.Fatalf("empty globals: %+v %v", g, err)
	}
	g.Variables = []models.KeyValue{{Key: "a", Value: "1", Enabled: true}}
	if err := s.SaveGlobals(g); err != nil {
		t.Fatal(err)
	}
	if list, _ := s.List(); len(list) != 0 {
		t.Fatalf("globals must not be listed as an environment: %+v", list)
	}
	e1, _ := s.Save(models.Environment{Name: "globals"})
	if e1.ID == GlobalsID {
		t.Fatal("an environment named globals must not clobber the globals file")
	}
	e2, _ := s.Save(models.Environment{Name: "Dev"})
	e3, _ := s.Save(models.Environment{Name: "Dev"})
	if e2.ID != "dev" || e3.ID != "dev-2" {
		t.Fatalf("ids: %s %s", e2.ID, e3.ID)
	}
	if err := s.Delete("../x"); err == nil {
		t.Fatal("path traversal id must be rejected")
	}
	if err := s.Delete(GlobalsID); err == nil {
		t.Fatal("globals cannot be deleted")
	}
	if err := s.Delete(e2.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Save(models.Environment{Name: "  "}); err == nil {
		t.Fatal("blank name must be rejected")
	}
}
