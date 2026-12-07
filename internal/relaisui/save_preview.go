package relaisui

import (
	"TcNo-Acc-Switcher/internal/basic"
	"TcNo-Acc-Switcher/internal/security"
	"errors"
	"os"
	"strings"
)

type SavePreview struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	SavedName string `json:"savedName"`
}

func (s *Service) PreviewSave(key string) (SavePreview, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.savePreview(key)
}

func (s *Service) savePreview(key string) (SavePreview, error) {
	var p SavePreview
	if key != epic && key != classicEpic && key != riot {
		return p, errors.New("Plateforme indisponible.")
	}
	if err := security.RequireUnlocked(); err != nil {
		return p, err
	}
	id, err := basic.CurrentLiveUniqueID(basic.FlowDeps{PS: s.platform}, key)
	if key == epic && errors.Is(err, os.ErrNotExist) {
		return p, errors.New("Aucune session Aperçu trouvée. Si vous utilisez le lanceur classique, sélectionnez Classique sur la page Epic Games.")
	}
	if key == classicEpic && (errors.Is(err, os.ErrNotExist) || (err == nil && id == "")) {
		return p, errors.New("Connectez-vous au lanceur Epic classique et cochez « Se souvenir de moi », puis réessayez.")
	}
	// Riot creates its local profile marker during the very first save.
	if err != nil && !(key == riot && errors.Is(err, os.ErrNotExist)) {
		return p, err
	}
	p.ID = id
	if key == epic {
		if id == "" {
			return p, errors.New("Connectez-vous dans le lanceur, puis réessayez.")
		}
		live, err := s.liveIdentity()
		if err != nil {
			return p, err
		}
		if live != nil {
			if !strings.EqualFold(id, live.ID) {
				return p, errors.New("Le compte connecté a changé. Actualise la liste.")
			}
			p.Name = live.Name
		}
	}
	rows, err := s.core.GetAccountsList(key)
	if err != nil {
		return p, err
	}
	for _, a := range rows {
		if id != "" && strings.EqualFold(a.UniqueID, id) {
			p.SavedName = a.DisplayName
			break
		}
	}
	return p, nil
}

func (s *Service) ConfirmSave(key, expectedID, name string, refresh bool) (string, error) {
	var warning string
	err := s.exclusive(func() error {
		p, err := s.savePreview(key)
		if err != nil {
			return err
		}
		if !strings.EqualFold(p.ID, expectedID) || refresh != (p.SavedName != "") {
			return errors.New("Le compte connecté a changé. Actualise la liste.")
		}
		if refresh {
			name = p.SavedName
		} else {
			name = strings.TrimSpace(name)
			if err := validateName(name); err != nil {
				return err
			}
		}
		exe, err := s.platform.ResolvePlatformExeFullPath(key)
		if err != nil {
			return err
		}
		if st, e := os.Stat(exe); e != nil || !st.Mode().IsRegular() {
			return errors.New("Lanceur introuvable. Vérifiez son emplacement dans les réglages.")
		}
		s.warning = ""
		err = s.core.SaveCurrentExpected(key, name, expectedID)
		warning = s.warning
		return err
	})
	return warning, err
}
