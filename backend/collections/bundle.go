package collections

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"volley/backend/fsutil"
	"volley/backend/models"
)

// Bundle exports a collection or folder as a portable in-memory tree.
func (s *Store) Bundle(path string) (models.Bundle, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	path = strings.Trim(path, "/")
	if isRequestPath(path) || !s.isDirNode(path) {
		return models.Bundle{}, errors.New("select a collection or folder")
	}
	b, err := s.bundle(path)
	if err != nil {
		return b, err
	}
	b.Format, b.Version = "volley-collection", 1
	return b, nil
}

func (s *Store) bundle(path string) (models.Bundle, error) {
	meta, err := s.readMeta(path)
	if err != nil {
		return models.Bundle{}, err
	}
	b := models.Bundle{Name: meta.Name, Meta: meta, Requests: []models.Request{}, Folders: []models.Bundle{}}
	for _, n := range s.listDir(path, false) {
		if n.Type == models.NodeRequest {
			if r, err := s.readRequest(n.Path); err == nil {
				b.Requests = append(b.Requests, r)
			}
			continue
		}
		child, err := s.bundle(n.Path)
		if err != nil {
			continue
		}
		b.Folders = append(b.Folders, child)
	}
	return b, nil
}

// ImportBundle writes a bundle as a new top level collection and returns its
// path together with the number of requests created.
func (s *Store) ImportBundle(b models.Bundle) (string, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if strings.TrimSpace(b.Name) == "" {
		b.Name = "Imported Collection"
	}
	node, err := s.writeBundle("", b)
	if err != nil {
		return "", 0, err
	}
	return node.Path, countRequests(b), nil
}

func countRequests(b models.Bundle) int {
	n := len(b.Requests)
	for _, f := range b.Folders {
		n += countRequests(f)
	}
	return n
}

// writeBundle creates b as a directory under parent ("" for a collection).
func (s *Store) writeBundle(parent string, b models.Bundle) (*models.TreeNode, error) {
	typ := models.NodeFolder
	if parent == "" {
		typ = models.NodeCollection
	}
	node, err := s.createDir(parent, cleanName(b.Name, "Untitled"), typ)
	if err != nil {
		return nil, err
	}
	meta := b.Meta
	meta.Name = node.Name
	if old, err := s.readMeta(node.Path); err == nil {
		meta.Seq = old.Seq
	}
	if err := s.writeMeta(node.Path, meta); err != nil {
		return nil, err
	}
	for _, r := range b.Requests {
		r.ID = ""
		if _, err := s.createRequest(node.Path, r); err != nil {
			return nil, err
		}
	}
	for _, f := range b.Folders {
		if _, err := s.writeBundle(node.Path, f); err != nil {
			return nil, err
		}
	}
	return s.nodeAt(node.Path)
}

// EnsureWorkspaceFiles writes a .gitignore that keeps secrets and history out
// of git, once.
func EnsureWorkspaceFiles(workspace string) error {
	p := filepath.Join(workspace, ".gitignore")
	if fsutil.Exists(p) {
		return nil
	}
	return os.WriteFile(p, []byte("# Volley: keep secrets and local state out of git\n*.secrets.local.json\n*.local.json\nmock.json\n"), 0o644)
}
