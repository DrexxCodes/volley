// Package collections is the file-based collection store. Everything is plain
// JSON on disk so a workspace can be committed to git:
//
//	<workspace>/collections/
//	  my-api/                      a collection (directory)
//	    collection.json            its metadata (headers, variables, auth)
//	    users/                     a folder
//	      folder.json
//	      get-user.request.json    a request
//
// A node is identified by its slash separated path relative to the
// collections directory, for example "my-api/users/get-user.request.json".
package collections

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"volley/backend/fsutil"
	"volley/backend/internal/ids"
	"volley/backend/models"
)

const (
	collectionFile = "collection.json"
	folderFile     = "folder.json"
	requestSuffix  = ".request.json"
)

// Store reads and writes the collections tree.
type Store struct {
	mu   sync.Mutex
	root string
}

// Open creates <workspace>/collections if needed.
func Open(workspace string) (*Store, error) {
	root := filepath.Join(workspace, "collections")
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, err
	}
	return &Store{root: root}, nil
}

// Root returns the absolute collections directory.
func (s *Store) Root() string { return s.root }

func isRequestPath(p string) bool { return strings.HasSuffix(p, requestSuffix) }

func (s *Store) abs(path string) (string, error) {
	path = strings.Trim(strings.ReplaceAll(path, "\\", "/"), "/")
	if path == "" {
		return "", errors.New("path is required")
	}
	return fsutil.SafeJoin(s.root, path)
}

func metaFileName(rel string) string {
	if !strings.Contains(rel, "/") {
		return collectionFile
	}
	return folderFile
}

func join(parent, name string) string {
	if parent == "" {
		return name
	}
	return parent + "/" + name
}

func parentOf(path string) string {
	if i := strings.LastIndexByte(path, '/'); i >= 0 {
		return path[:i]
	}
	return ""
}

func (s *Store) readMeta(rel string) (models.FolderMeta, error) {
	abs, err := s.abs(rel)
	if err != nil {
		return models.FolderMeta{}, err
	}
	var m models.FolderMeta
	if err := fsutil.ReadJSON(filepath.Join(abs, metaFileName(rel)), &m); err != nil {
		return m, err
	}
	m.Normalize()
	if m.Name == "" {
		m.Name = filepath.Base(abs)
	}
	return m, nil
}

func (s *Store) writeMeta(rel string, m models.FolderMeta) error {
	abs, err := s.abs(rel)
	if err != nil {
		return err
	}
	m.Normalize()
	return fsutil.WriteJSON(filepath.Join(abs, metaFileName(rel)), m)
}

func (s *Store) readRequest(rel string) (models.Request, error) {
	abs, err := s.abs(rel)
	if err != nil {
		return models.Request{}, err
	}
	var r models.Request
	if err := fsutil.ReadJSON(abs, &r); err != nil {
		return r, err
	}
	r.Normalize()
	return r, nil
}

func (s *Store) isDirNode(rel string) bool {
	abs, err := s.abs(rel)
	if err != nil {
		return false
	}
	return fsutil.Exists(filepath.Join(abs, metaFileName(rel)))
}

func (s *Store) nextSeq(dirRel string) int {
	abs := s.root
	if dirRel != "" {
		a, err := s.abs(dirRel)
		if err != nil {
			return 1
		}
		abs = a
	}
	entries, err := os.ReadDir(abs)
	if err != nil {
		return 1
	}
	max := 0
	for _, e := range entries {
		rel := join(dirRel, e.Name())
		if e.IsDir() {
			if m, err := s.readMeta(rel); err == nil && m.Seq > max {
				max = m.Seq
			}
		} else if isRequestPath(e.Name()) {
			if r, err := s.readRequest(rel); err == nil && r.Seq > max {
				max = r.Seq
			}
		}
	}
	return max + 1
}

// List returns the full tree (collections at the top level).
func (s *Store) List() ([]*models.TreeNode, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.listDir("", true), nil
}

type sortable struct {
	node *models.TreeNode
	seq  int
}

func (s *Store) listDir(rel string, top bool) []*models.TreeNode {
	abs := s.root
	if rel != "" {
		abs = filepath.Join(s.root, filepath.FromSlash(rel))
	}
	entries, err := os.ReadDir(abs)
	if err != nil {
		return []*models.TreeNode{}
	}
	var dirs, reqs []sortable
	for _, e := range entries {
		childRel := join(rel, e.Name())
		if e.IsDir() {
			m, err := s.readMeta(childRel)
			if err != nil {
				continue
			}
			typ := models.NodeFolder
			if top {
				typ = models.NodeCollection
			}
			dirs = append(dirs, sortable{&models.TreeNode{
				Path: childRel, Name: m.Name, Type: typ,
				Children: s.listDir(childRel, false),
			}, m.Seq})
		} else if isRequestPath(e.Name()) && !top {
			r, err := s.readRequest(childRel)
			if err != nil {
				continue
			}
			reqs = append(reqs, sortable{&models.TreeNode{
				Path: childRel, Name: r.Name, Type: models.NodeRequest,
				Kind: r.Kind, Method: r.Method, Children: []*models.TreeNode{},
			}, r.Seq})
		}
	}
	out := make([]*models.TreeNode, 0, len(dirs)+len(reqs))
	for _, group := range [][]sortable{dirs, reqs} {
		sort.SliceStable(group, func(i, j int) bool {
			if group[i].seq != group[j].seq {
				return group[i].seq < group[j].seq
			}
			return strings.ToLower(group[i].node.Name) < strings.ToLower(group[j].node.Name)
		})
		for _, g := range group {
			out = append(out, g.node)
		}
	}
	return out
}

func cleanName(name, fallback string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return fallback
	}
	return name
}

// CreateCollection creates a new top level collection.
func (s *Store) CreateCollection(name string) (*models.TreeNode, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.createDir("", cleanName(name, "New Collection"), models.NodeCollection)
}

// CreateFolder creates a folder inside a collection or folder.
func (s *Store) CreateFolder(parent, name string) (*models.TreeNode, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if parent == "" || !s.isDirNode(parent) {
		return nil, errors.New("parent collection or folder not found")
	}
	return s.createDir(parent, cleanName(name, "New Folder"), models.NodeFolder)
}

func (s *Store) createDir(parent, name, typ string) (*models.TreeNode, error) {
	parentAbs := s.root
	if parent != "" {
		a, err := s.abs(parent)
		if err != nil {
			return nil, err
		}
		parentAbs = a
	}
	dir := fsutil.UniqueName(parentAbs, fsutil.Slug(name), "")
	rel := join(parent, dir)
	if err := os.MkdirAll(filepath.Join(parentAbs, dir), 0o755); err != nil {
		return nil, err
	}
	meta := models.FolderMeta{Name: name, Seq: s.nextSeq(parent)}
	if err := s.writeMeta(rel, meta); err != nil {
		return nil, err
	}
	return &models.TreeNode{Path: rel, Name: name, Type: typ, Children: []*models.TreeNode{}}, nil
}

// CreateRequest stores req in parent and returns its node.
func (s *Store) CreateRequest(parent string, req models.Request) (*models.TreeNode, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if parent == "" || !s.isDirNode(parent) {
		return nil, errors.New("parent collection or folder not found")
	}
	return s.createRequest(parent, req)
}

func (s *Store) createRequest(parent string, req models.Request) (*models.TreeNode, error) {
	parentAbs, err := s.abs(parent)
	if err != nil {
		return nil, err
	}
	req.Normalize()
	req.Name = cleanName(req.Name, "New Request")
	if req.ID == "" {
		req.ID = ids.UUID()
	}
	req.Seq = s.nextSeq(parent)
	file := fsutil.UniqueName(parentAbs, fsutil.Slug(req.Name), requestSuffix)
	if err := fsutil.WriteJSON(filepath.Join(parentAbs, file), req); err != nil {
		return nil, err
	}
	return requestNode(join(parent, file), req), nil
}

func requestNode(path string, r models.Request) *models.TreeNode {
	return &models.TreeNode{
		Path: path, Name: r.Name, Type: models.NodeRequest,
		Kind: r.Kind, Method: r.Method, Children: []*models.TreeNode{},
	}
}

// GetRequest loads a saved request.
func (s *Store) GetRequest(path string) (models.Request, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !isRequestPath(path) {
		return models.Request{}, errors.New("not a request path")
	}
	return s.readRequest(path)
}

// SaveRequest overwrites a saved request. The path stays stable: use
// RenameNode to change the file name.
func (s *Store) SaveRequest(path string, req models.Request) (*models.TreeNode, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !isRequestPath(path) {
		return nil, errors.New("not a request path")
	}
	abs, err := s.abs(path)
	if err != nil {
		return nil, err
	}
	old, err := s.readRequest(path)
	if err != nil {
		return nil, err
	}
	req.Normalize()
	req.Name = cleanName(req.Name, old.Name)
	if req.ID == "" {
		req.ID = old.ID
	}
	req.Seq = old.Seq
	if err := fsutil.WriteJSON(abs, req); err != nil {
		return nil, err
	}
	return requestNode(path, req), nil
}

// GetFolderMeta returns the metadata of a collection or folder.
func (s *Store) GetFolderMeta(path string) (models.FolderMeta, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.readMeta(strings.Trim(path, "/"))
}

// SaveFolderMeta overwrites the metadata of a collection or folder. The
// display name is changed through RenameNode, so Name and Seq are kept.
func (s *Store) SaveFolderMeta(path string, meta models.FolderMeta) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	path = strings.Trim(path, "/")
	old, err := s.readMeta(path)
	if err != nil {
		return err
	}
	meta.Name, meta.Seq = old.Name, old.Seq
	return s.writeMeta(path, meta)
}

// Chain returns the metadata of every ancestor of path, outermost (the
// collection) first. The node itself is not included.
func (s *Store) Chain(path string) []models.FolderMeta {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.chain(path)
}

func (s *Store) chain(path string) []models.FolderMeta {
	out := []models.FolderMeta{}
	parts := strings.Split(strings.Trim(path, "/"), "/")
	for i := 1; i < len(parts); i++ {
		m, err := s.readMeta(strings.Join(parts[:i], "/"))
		if err != nil {
			continue
		}
		out = append(out, m)
	}
	return out
}

// RenameNode renames a node and its file or directory.
func (s *Store) RenameNode(path, newName string) (*models.TreeNode, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	path = strings.Trim(path, "/")
	newName = strings.TrimSpace(newName)
	if newName == "" {
		return nil, errors.New("name is required")
	}
	abs, err := s.abs(path)
	if err != nil {
		return nil, err
	}
	parent := parentOf(path)
	parentAbs := filepath.Dir(abs)
	if isRequestPath(path) {
		req, err := s.readRequest(path)
		if err != nil {
			return nil, err
		}
		req.Name = newName
		file := filepath.Base(abs)
		if want := fsutil.Slug(newName) + requestSuffix; want != file {
			file = fsutil.UniqueName(parentAbs, fsutil.Slug(newName), requestSuffix)
		}
		if err := fsutil.WriteJSON(filepath.Join(parentAbs, file), req); err != nil {
			return nil, err
		}
		if file != filepath.Base(abs) {
			_ = os.Remove(abs)
		}
		return requestNode(join(parent, file), req), nil
	}
	meta, err := s.readMeta(path)
	if err != nil {
		return nil, err
	}
	meta.Name = newName
	dir := filepath.Base(abs)
	if want := fsutil.Slug(newName); want != dir {
		dir = fsutil.UniqueName(parentAbs, want, "")
		if err := os.Rename(abs, filepath.Join(parentAbs, dir)); err != nil {
			return nil, err
		}
	}
	newPath := join(parent, dir)
	if err := s.writeMeta(newPath, meta); err != nil {
		return nil, err
	}
	typ := models.NodeFolder
	if parent == "" {
		typ = models.NodeCollection
	}
	return &models.TreeNode{Path: newPath, Name: newName, Type: typ, Children: s.listDir(newPath, false)}, nil
}

// DeleteNode removes a collection, folder or request.
func (s *Store) DeleteNode(path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	abs, err := s.abs(path)
	if err != nil {
		return err
	}
	if abs == s.root {
		return errors.New("refusing to delete the collections root")
	}
	return os.RemoveAll(abs)
}

// DuplicateNode copies a node next to the original.
func (s *Store) DuplicateNode(path string) (*models.TreeNode, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	path = strings.Trim(path, "/")
	parent := parentOf(path)
	if isRequestPath(path) {
		req, err := s.readRequest(path)
		if err != nil {
			return nil, err
		}
		req.ID = ""
		req.Name += " copy"
		return s.createRequest(parent, req)
	}
	b, err := s.bundle(path)
	if err != nil {
		return nil, err
	}
	b.Name += " copy"
	b.Meta.Name = b.Name
	return s.writeBundle(parent, b)
}

// MoveNode moves a node into another collection or folder.
func (s *Store) MoveNode(path, newParent string) (*models.TreeNode, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	path = strings.Trim(path, "/")
	newParent = strings.Trim(newParent, "/")
	if newParent == "" {
		return nil, errors.New("target collection or folder is required")
	}
	if !s.isDirNode(newParent) {
		return nil, errors.New("target is not a collection or folder")
	}
	if newParent == parentOf(path) {
		return s.nodeAt(path)
	}
	if newParent == path || strings.HasPrefix(newParent, path+"/") {
		return nil, errors.New("cannot move a folder into itself")
	}
	if !isRequestPath(path) && !strings.Contains(path, "/") {
		return nil, errors.New("collections cannot be moved")
	}
	src, err := s.abs(path)
	if err != nil {
		return nil, err
	}
	dstParent, err := s.abs(newParent)
	if err != nil {
		return nil, err
	}
	var name string
	if isRequestPath(path) {
		name = fsutil.UniqueName(dstParent, strings.TrimSuffix(filepath.Base(src), requestSuffix), requestSuffix)
	} else {
		name = fsutil.UniqueName(dstParent, filepath.Base(src), "")
	}
	if err := os.Rename(src, filepath.Join(dstParent, name)); err != nil {
		return nil, err
	}
	return s.nodeAt(join(newParent, name))
}

func (s *Store) nodeAt(path string) (*models.TreeNode, error) {
	if isRequestPath(path) {
		r, err := s.readRequest(path)
		if err != nil {
			return nil, err
		}
		return requestNode(path, r), nil
	}
	m, err := s.readMeta(path)
	if err != nil {
		return nil, err
	}
	typ := models.NodeFolder
	if !strings.Contains(path, "/") {
		typ = models.NodeCollection
	}
	return &models.TreeNode{Path: path, Name: m.Name, Type: typ, Children: s.listDir(path, false)}, nil
}

// Item is one request with the tree path it was loaded from.
type Item struct {
	Path    string
	Request models.Request
}

// Flatten returns the requests under path in tree order: a single request, or
// every request of a collection or folder (depth first).
func (s *Store) Flatten(path string) ([]Item, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	path = strings.Trim(path, "/")
	if path == "" {
		return nil, errors.New("path is required")
	}
	if isRequestPath(path) {
		r, err := s.readRequest(path)
		if err != nil {
			return nil, err
		}
		return []Item{{Path: path, Request: r}}, nil
	}
	if !s.isDirNode(path) {
		return nil, errors.New("collection or folder not found")
	}
	var out []Item
	var walk func(nodes []*models.TreeNode)
	walk = func(nodes []*models.TreeNode) {
		for _, n := range nodes {
			if n.Type == models.NodeRequest {
				if r, err := s.readRequest(n.Path); err == nil {
					out = append(out, Item{Path: n.Path, Request: r})
				}
			} else {
				walk(n.Children)
			}
		}
	}
	walk(s.listDir(path, false))
	return out, nil
}
