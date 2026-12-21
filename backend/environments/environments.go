// Package environments stores named variable sets as one JSON file each, plus
// a globals file. Values of variables marked secret are written to a sibling
// *.secrets.local.json file that the workspace .gitignore excludes, so the
// shareable file never contains them.
package environments

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"volley/backend/fsutil"
	"volley/backend/models"
)

// GlobalsID is the reserved id of the globals environment.
const GlobalsID = "globals"

const (
	envSuffix    = ".env.json"
	secretSuffix = ".secrets.local.json"
)

type envFile struct {
	Name      string            `json:"name"`
	Variables []models.KeyValue `json:"variables"`
}

// Store reads and writes environments under <workspace>/environments.
type Store struct {
	mu  sync.Mutex
	dir string
}

// Open creates the environments directory if needed.
func Open(workspace string) (*Store, error) {
	dir := filepath.Join(workspace, "environments")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return &Store{dir: dir}, nil
}

// List returns all environments except globals, sorted by name.
func (s *Store) List() ([]models.Environment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil, err
	}
	out := []models.Environment{}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, envSuffix) {
			continue
		}
		id := strings.TrimSuffix(name, envSuffix)
		if id == GlobalsID {
			continue
		}
		env, err := s.load(id)
		if err != nil {
			continue
		}
		out = append(out, env)
	}
	sort.Slice(out, func(i, j int) bool {
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out, nil
}

// Get returns one environment by id.
func (s *Store) Get(id string) (models.Environment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.load(id)
}

// Globals returns the globals environment (empty when none exists yet).
func (s *Store) Globals() (models.Environment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	env, err := s.load(GlobalsID)
	if errors.Is(err, os.ErrNotExist) {
		return models.Environment{ID: GlobalsID, Name: "Globals", Variables: []models.KeyValue{}}, nil
	}
	return env, err
}

// SaveGlobals persists the globals environment.
func (s *Store) SaveGlobals(env models.Environment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	env.ID = GlobalsID
	if env.Name == "" {
		env.Name = "Globals"
	}
	return s.write(env)
}

// Save creates (empty ID) or updates an environment and returns it.
func (s *Store) Save(env models.Environment) (models.Environment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	env.Name = strings.TrimSpace(env.Name)
	if env.Name == "" {
		return env, errors.New("environment name is required")
	}
	if env.ID == "" {
		base := fsutil.Slug(env.Name)
		if base == GlobalsID {
			base = "globals-env"
		}
		env.ID = strings.TrimSuffix(fsutil.UniqueName(s.dir, base, envSuffix), envSuffix)
	}
	if err := s.write(env); err != nil {
		return env, err
	}
	return s.load(env.ID)
}

// Delete removes an environment and its secrets file.
func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if id == "" || id == GlobalsID || strings.ContainsAny(id, `/\`) {
		return errors.New("invalid environment id")
	}
	_ = os.Remove(filepath.Join(s.dir, id+secretSuffix))
	return os.Remove(filepath.Join(s.dir, id+envSuffix))
}

func (s *Store) write(env models.Environment) error {
	if strings.ContainsAny(env.ID, `/\`) || env.ID == "" {
		return errors.New("invalid environment id")
	}
	secrets := map[string]string{}
	vars := make([]models.KeyValue, 0, len(env.Variables))
	for _, v := range env.Variables {
		if v.Secret {
			if v.Key != "" {
				secrets[v.Key] = v.Value
			}
			v.Value = ""
		}
		vars = append(vars, v)
	}
	if err := fsutil.WriteJSON(filepath.Join(s.dir, env.ID+envSuffix), envFile{Name: env.Name, Variables: vars}); err != nil {
		return err
	}
	secretPath := filepath.Join(s.dir, env.ID+secretSuffix)
	if len(secrets) == 0 {
		_ = os.Remove(secretPath)
		return nil
	}
	return fsutil.WriteJSON(secretPath, secrets)
}

func (s *Store) load(id string) (models.Environment, error) {
	if strings.ContainsAny(id, `/\`) || id == "" {
		return models.Environment{}, errors.New("invalid environment id")
	}
	var f envFile
	if err := fsutil.ReadJSON(filepath.Join(s.dir, id+envSuffix), &f); err != nil {
		return models.Environment{}, err
	}
	secrets := map[string]string{}
	_ = fsutil.ReadJSON(filepath.Join(s.dir, id+secretSuffix), &secrets)
	if f.Variables == nil {
		f.Variables = []models.KeyValue{}
	}
	for i := range f.Variables {
		if f.Variables[i].Secret {
			f.Variables[i].Value = secrets[f.Variables[i].Key]
		}
	}
	return models.Environment{ID: id, Name: f.Name, Variables: f.Variables}, nil
}
