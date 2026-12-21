package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http/cookiejar"

	"volley/backend/fsutil"
	"volley/backend/importers"
	"volley/backend/models"
)

// ---- History and settings -------------------------------------------------

// ListHistory returns sent requests, newest first.
func (s *Service) ListHistory() []models.HistoryEntry { return s.history.List() }

// DeleteHistoryEntry removes one history entry.
func (s *Service) DeleteHistoryEntry(id string) error { return s.history.Delete(id) }

// ClearHistory removes all history.
func (s *Service) ClearHistory() error { return s.history.Clear() }

// GetSettings returns the global settings.
func (s *Service) GetSettings() models.Settings { return s.settings.Get() }

// SaveSettings stores new settings. Changing the workspace folder reloads
// collections, environments and the mock server from the new location.
func (s *Service) SaveSettings(in models.Settings) (models.Settings, error) {
	old := s.settings.Get()
	saved, err := s.settings.Save(in)
	if err != nil {
		return old, err
	}
	if saved.WorkspaceDir != old.WorkspaceDir {
		if err := s.openWorkspace(saved.WorkspaceDir); err != nil {
			_, _ = s.settings.Save(old)
			return old, errors.New("cannot use that workspace folder: " + err.Error())
		}
	}
	s.history.SetLimit(saved.HistoryLimit)
	return saved, nil
}

// ClearCookies empties the cookie jar.
func (s *Service) ClearCookies() {
	jar, _ := cookiejar.New(nil)
	s.jarMu.Lock()
	s.jar = jar
	s.jarMu.Unlock()
}

// ---- Import and export ----------------------------------------------------

// DetectImportFormat guesses the format of pasted or loaded text.
func (s *Service) DetectImportFormat(text string) string { return importers.Detect(text) }

// ImportData imports collections and environments from text. format is one of
// auto, curl, postman, insomnia, openapi or volley.
func (s *Service) ImportData(format, text string) (models.ImportSummary, error) {
	sum := models.ImportSummary{Collections: []string{}, Warnings: []string{}}
	res, err := importers.Parse(format, text)
	if err != nil {
		return sum, err
	}
	st := s.stores()
	sum.Format = res.Format
	for _, b := range res.Bundles {
		path, n, err := st.cols.ImportBundle(b)
		if err != nil {
			return sum, err
		}
		sum.Collections = append(sum.Collections, path)
		sum.Requests += n
	}
	for _, e := range res.Environments {
		e.ID = ""
		if _, err := st.envs.Save(e); err != nil {
			sum.Warnings = append(sum.Warnings, "Could not save environment "+e.Name+": "+err.Error())
			continue
		}
		sum.Environments++
	}
	sum.Warnings = append(sum.Warnings, res.Warnings...)
	return sum, nil
}

// ExportCollection exports a collection or folder. format is volley or
// postman. The UI turns the result into a file download.
func (s *Service) ExportCollection(path, format string) (models.ExportedFile, error) {
	b, err := s.stores().cols.Bundle(path)
	if err != nil {
		return models.ExportedFile{}, err
	}
	stem := fsutil.Slug(b.Name)
	switch format {
	case "postman":
		data, err := importers.ExportPostman(b)
		if err != nil {
			return models.ExportedFile{}, err
		}
		return models.ExportedFile{FileName: stem + ".postman_collection.json", MimeType: "application/json", Content: string(data)}, nil
	case "", "volley":
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		if err := enc.Encode(b); err != nil {
			return models.ExportedFile{}, err
		}
		return models.ExportedFile{FileName: stem + ".volley.json", MimeType: "application/json", Content: buf.String()}, nil
	}
	return models.ExportedFile{}, errors.New("unknown export format: " + format)
}
