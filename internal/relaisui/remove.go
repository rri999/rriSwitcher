package relaisui

import (
	"TcNo-Acc-Switcher/internal/platform"
	"TcNo-Acc-Switcher/internal/security"
	"errors"
	"path/filepath"
	"strings"
)

func (s *Service) RemoveAccount(key, id string) error {
	return s.exclusive(func() error {
		if err := security.RequireUnlocked(); err != nil {
			return err
		}
		if !supported(key) || !filepath.IsLocal(id) || filepath.Base(id) != id || id == "." || strings.Contains(id, ":") {
			return errors.New("Compte inconnu.")
		}
		rows, err := s.launcherRows(key)
		if err != nil {
			return err
		}
		for _, row := range rows {
			if row.ID != id {
				continue
			}
			if key == "Steam" {
				return s.platform.SetSteamHidden(id, row.Name)
			}
			if err = s.platform.SetAccountAppearance(key, id, platform.AccountAppearance{}); err != nil {
				return err
			}
			if err = s.core.SetAccountNote(key, id, ""); err != nil {
				return err
			}
			return s.core.ForgetAccount(key, id)
		}
		return errors.New("Compte inconnu.")
	})
}
func (s *Service) HiddenSteamAccounts() (map[string]string, error) {
	if err := security.RequireUnlocked(); err != nil {
		return nil, err
	}
	return s.platform.HiddenSteamAccounts()
}
func (s *Service) ShowSteamAccount(id string) error {
	return s.exclusive(func() error {
		if err := security.RequireUnlocked(); err != nil {
			return err
		}
		return s.platform.SetSteamHidden(id, "")
	})
}
