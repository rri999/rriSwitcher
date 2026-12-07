package relaisui

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"TcNo-Acc-Switcher/internal/updater"
)

// Quitting is set when rriSwitcher is really going to exit (update restart), so the
// window-close hook lets the process end instead of hiding the window.
var Quitting atomic.Bool

type updateState struct {
	mu      sync.Mutex
	release *updater.Release
	staged  string
}

// UpdateInfo describes what the interface shows about updates.
type UpdateInfo struct {
	Configured bool   `json:"configured"`
	Available  bool   `json:"available"`
	Current    string `json:"current"`
	Version    string `json:"version"`
	Notes      string `json:"notes"`
	Staged     bool   `json:"staged"`
}

func (s *Service) updateClient() *updater.Client {
	return &updater.Client{Repo: UpdateRepository, UserAgent: "rriSwitcher/" + Version}
}

func currentExecutable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(exe)
}

// CheckUpdate asks GitHub for the latest release. No release or an up-to-date
// install is not an error.
func (s *Service) CheckUpdate() (UpdateInfo, error) {
	info := UpdateInfo{Current: Version, Configured: updater.ValidRepo(UpdateRepository)}
	if !info.Configured {
		return info, nil
	}
	rel, err := s.updateClient().Latest(context.Background())
	if errors.Is(err, updater.ErrNoRelease) {
		return info, nil
	}
	if err != nil {
		return info, err
	}
	if !updater.Newer(Version, rel.Version) {
		return info, nil
	}
	s.update.mu.Lock()
	defer s.update.mu.Unlock()
	if s.update.release == nil || s.update.release.Version != rel.Version {
		s.update.release, s.update.staged = rel, ""
	}
	if _, err := os.Stat(s.update.staged); err != nil {
		s.update.staged = ""
	}
	info.Available, info.Version, info.Notes = true, rel.Version, rel.Notes
	info.Staged = s.update.staged != ""
	return info, nil
}

// DownloadUpdate fetches and verifies the release; nothing is replaced yet.
func (s *Service) DownloadUpdate() error {
	s.update.mu.Lock()
	defer s.update.mu.Unlock()
	rel := s.update.release
	if rel == nil {
		return errors.New("Aucune mise à jour à télécharger. Recherche d’abord une mise à jour.")
	}
	target, err := currentExecutable()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	defer cancel()
	staged, err := s.updateClient().Download(ctx, rel, target, nil)
	if err != nil {
		return err
	}
	s.update.staged = staged
	return nil
}
