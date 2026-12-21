package api

import (
	"errors"
	"sort"
	"strings"

	"volley/backend/models"
)

// ---- Collections ----------------------------------------------------------

// ListCollections returns the sidebar tree.
func (s *Service) ListCollections() ([]*models.TreeNode, error) {
	return s.stores().cols.List()
}

// CreateCollection creates a collection.
func (s *Service) CreateCollection(name string) (*models.TreeNode, error) {
	return s.stores().cols.CreateCollection(name)
}

// CreateFolder creates a folder inside a collection or folder.
func (s *Service) CreateFolder(parentPath, name string) (*models.TreeNode, error) {
	return s.stores().cols.CreateFolder(parentPath, name)
}

// CreateRequest saves a new request in a collection or folder.
func (s *Service) CreateRequest(parentPath string, req models.Request) (*models.TreeNode, error) {
	return s.stores().cols.CreateRequest(parentPath, req)
}

// GetRequest loads a saved request.
func (s *Service) GetRequest(path string) (models.Request, error) {
	return s.stores().cols.GetRequest(path)
}

// SaveRequest overwrites a saved request.
func (s *Service) SaveRequest(path string, req models.Request) (*models.TreeNode, error) {
	return s.stores().cols.SaveRequest(path, req)
}

// GetFolderMeta returns the inherited settings of a collection or folder.
func (s *Service) GetFolderMeta(path string) (models.FolderMeta, error) {
	return s.stores().cols.GetFolderMeta(path)
}

// SaveFolderMeta stores the inherited settings of a collection or folder.
func (s *Service) SaveFolderMeta(path string, meta models.FolderMeta) error {
	return s.stores().cols.SaveFolderMeta(path, meta)
}

// RenameNode renames a collection, folder or request.
func (s *Service) RenameNode(path, newName string) (*models.TreeNode, error) {
	return s.stores().cols.RenameNode(path, newName)
}

// DeleteNode deletes a collection, folder or request.
func (s *Service) DeleteNode(path string) error { return s.stores().cols.DeleteNode(path) }

// DuplicateNode copies a collection, folder or request.
func (s *Service) DuplicateNode(path string) (*models.TreeNode, error) {
	return s.stores().cols.DuplicateNode(path)
}

// MoveNode moves a folder or request into another collection or folder.
func (s *Service) MoveNode(path, newParentPath string) (*models.TreeNode, error) {
	return s.stores().cols.MoveNode(path, newParentPath)
}

// ---- Environments and variables -------------------------------------------

// ListEnvironments returns all environments (without globals).
func (s *Service) ListEnvironments() ([]models.Environment, error) {
	return s.stores().envs.List()
}

// SaveEnvironment creates (empty id) or updates an environment.
func (s *Service) SaveEnvironment(env models.Environment) (models.Environment, error) {
	return s.stores().envs.Save(env)
}

// DeleteEnvironment removes an environment, deactivating it when active.
func (s *Service) DeleteEnvironment(id string) error {
	if err := s.stores().envs.Delete(id); err != nil {
		return err
	}
	if s.settings.Get().ActiveEnvironment == id {
		return s.settings.SetActiveEnvironment("")
	}
	return nil
}

// GetGlobals returns the global variables.
func (s *Service) GetGlobals() (models.Environment, error) { return s.stores().envs.Globals() }

// SaveGlobals stores the global variables.
func (s *Service) SaveGlobals(env models.Environment) error { return s.stores().envs.SaveGlobals(env) }

// SetActiveEnvironment selects the active environment ("" for none).
func (s *Service) SetActiveEnvironment(id string) error {
	if id != "" {
		if _, err := s.stores().envs.Get(id); err != nil {
			return errors.New("environment not found")
		}
	}
	return s.settings.SetActiveEnvironment(id)
}

// ListVariables returns every variable visible to the request at path with
// the layer that wins ("" for a draft).
func (s *Service) ListVariables(path string) ([]models.ResolvedVariable, error) {
	in := s.input(path)
	merged := map[string]models.ResolvedVariable{}
	add := func(rows []models.KeyValue, source string) {
		for _, kv := range rows {
			if kv.Enabled && kv.Key != "" {
				merged[kv.Key] = models.ResolvedVariable{Key: kv.Key, Value: kv.Value, Source: source, Secret: kv.Secret}
			}
		}
	}
	add(in.Globals, "global")
	for _, m := range in.Chain {
		add(m.Variables, "collection")
	}
	add(in.Env, "environment")
	out := make([]models.ResolvedVariable, 0, len(merged))
	for _, v := range merged {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Key) < strings.ToLower(out[j].Key) })
	return out, nil
}
