package relaisui

import (
	"TcNo-Acc-Switcher/internal/basic"
	"TcNo-Acc-Switcher/internal/security"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type Identity struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Only the account identifier and display name are returned to the interface.
func (s *Service) liveIdentity() (*Identity, error) {
	if err := security.RequireUnlocked(); err != nil {
		return nil, err
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	file, err := os.Open(filepath.Join(dir, "com.epicgames.eglv2", "auth", "auth.json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var meta struct {
		Prod struct {
			Account struct {
				ID    string `json:"account_id"`
				IDAlt string `json:"id"`
				Name  string `json:"display_name"`
			} `json:"account_info"`
		} `json:"prod"`
	}
	if err = json.NewDecoder(io.LimitReader(file, 1024*1024)).Decode(&meta); err != nil {
		return nil, err
	}
	info := meta.Prod.Account
	name := strings.TrimSpace(info.Name)
	if name == "" {
		return nil, nil
	}
	id := strings.TrimSpace(info.ID)
	if id == "" {
		id = strings.TrimSpace(info.IDAlt)
	}
	if id == "" {
		// Some Preview releases only include a name here. Use the account ID
		// already defined by the engine for matching existing saves.
		id, err = basic.CurrentLiveUniqueID(basic.FlowDeps{PS: s.platform}, epic)
		if err != nil {
			return nil, err
		}
	}
	if id == "" {
		return nil, nil
	}
	return &Identity{id, name}, nil
}
func (s *Service) ConnectedAccount() (*Identity, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.liveIdentity()
}
func (s *Service) SaveDetected(id, name string) (string, error) {
	if err := validateName(strings.TrimSpace(name)); err != nil {
		return "", err
	}
	return s.change(func() error {
		current, err := s.liveIdentity()
		if err != nil {
			return err
		}
		if current == nil || !strings.EqualFold(id, current.ID) {
			return errors.New("Le compte connecté a changé. Actualise la liste.")
		}
		live, err := basic.CurrentLiveUniqueID(basic.FlowDeps{PS: s.platform}, epic)
		if err != nil {
			return err
		}
		if !strings.EqualFold(live, current.ID) {
			return errors.New("Le compte connecté a changé. Actualise la liste.")
		}
		accounts, err := s.core.GetAccountsList(epic)
		if err != nil {
			return err
		}
		for _, account := range accounts {
			if strings.EqualFold(account.UniqueID, id) {
				return errors.New("Ce compte est déjà enregistré.")
			}
		}
		return s.core.SaveCurrent(epic, strings.TrimSpace(name))
	})
}
