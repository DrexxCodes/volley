package api

import (
	"context"
	"errors"
	"runtime"
	"sync/atomic"
	"time"

	"volley/backend/updater"
)

var installing atomic.Bool

// ReleaseNotes returns the bundled changelog entry for the running version.
func (s *Service) ReleaseNotes() string {
	return updater.Section(s.opts.Changelog, s.opts.Version)
}

// CheckForUpdate looks for a newer release on GitHub.
func (s *Service) CheckForUpdate() (updater.Info, error) {
	return updater.Check(context.Background(), s.opts.Version)
}

// InstallUpdate downloads, verifies and starts the newest release. It returns
// the path of the downloaded file.
func (s *Service) InstallUpdate() (string, error) {
	if !installing.CompareAndSwap(false, true) {
		return "", errors.New("an update is already in progress")
	}
	defer installing.Store(false)

	path, err := updater.Download(context.Background(), s.opts.Version, runtime.GOOS, func(done, total int64) {
		s.emit("update:progress", map[string]int64{"done": done, "total": total})
	})
	if err != nil {
		return "", err
	}
	s.emit("update:installing", nil)
	quit, err := updater.Launch(path, runtime.GOOS)
	if err != nil {
		return "", err
	}
	if quit && s.opts.Quit != nil {
		time.AfterFunc(time.Second, s.opts.Quit)
	}
	return path, nil
}
