package relaisui

import (
	"TcNo-Acc-Switcher/internal/basic"
	"errors"
	"strings"
	"unicode"

	"TcNo-Acc-Switcher/internal/security"
	"TcNo-Acc-Switcher/internal/steam"
)

const (
	maxNoteRunes = 500
	maxTags      = 8
	maxTagRunes  = 24
)

func cleanTags(tags []string) ([]string, error) {
	seen := map[string]bool{}
	out := make([]string, 0, len(tags))
	for _, raw := range tags {
		name := strings.TrimSpace(strings.Map(func(r rune) rune {
			if unicode.IsControl(r) {
				return -1
			}
			return r
		}, raw))
		if name == "" || seen[strings.ToLower(name)] {
			continue
		}
		if len([]rune(name)) > maxTagRunes || len(name) > 64 {
			return nil, errors.New("Une étiquette est limitée à 24 caractères.")
		}
		seen[strings.ToLower(name)] = true
		out = append(out, name)
	}
	if len(out) > maxTags {
		return nil, errors.New("Un compte peut avoir 8 étiquettes au maximum.")
	}
	return out, nil
}

// SaveDetails replaces the note and the tags of one saved account.
func (s *Service) SaveDetails(id, note string, tags []string) error {
	return s.SaveLauncherDetails(epic, id, note, tags)
}
func (s *Service) SaveLauncherDetails(key, id, note string, tags []string) error {
	if !supported(key) {
		return errors.New("Plateforme indisponible.")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := security.RequireUnlocked(); err != nil {
		return err
	}
	note = strings.TrimSpace(note)
	if len([]rune(note)) > maxNoteRunes {
		return errors.New("La note est limitée à 500 caractères.")
	}
	wanted, err := cleanTags(tags)
	if err != nil {
		return err
	}
	accounts, err := s.launcherRows(key)
	if err != nil {
		return err
	}
	found := false
	for _, a := range accounts {
		found = found || a.ID == id
	}
	if !found {
		return errors.New("Ce compte est indisponible.")
	}
	if err := s.core.SetAccountNote(key, id, note); err != nil {
		return err
	}
	has := map[string]bool{}
	for _, row := range accounts {
		if row.ID != id {
			continue
		}
		for _, tag := range row.Tags {
			if containsFold(wanted, tag.Name) {
				has[strings.ToLower(tag.Name)] = true
			} else if err := s.core.RemoveTagFromAccount(key, id, tag.ID); err != nil {
				return err
			}
		}
	}
	definitions, err := s.core.ListTagDefinitions(key)
	if err != nil {
		return err
	}
	for _, name := range wanted {
		if has[strings.ToLower(name)] {
			continue
		}
		existing := ""
		for _, def := range definitions {
			if strings.EqualFold(def.Name, name) {
				existing = def.ID
				break
			}
		}
		if existing != "" {
			err = s.core.AddTagToAccount(key, id, existing)
		} else {
			_, err = s.core.CreateTagAndAddToAccount(key, id, name)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func containsFold(list []string, value string) bool {
	for _, item := range list {
		if strings.EqualFold(item, value) {
			return true
		}
	}
	return false
}

// SaveOrder stores the custom order of the saved accounts, as chosen by drag and drop.
func (s *Service) SaveOrder(order []string) error { return s.SaveLauncherOrder(epic, order) }
func (s *Service) SaveLauncherOrder(key string, order []string) error {
	if !supported(key) {
		return errors.New("Plateforme indisponible.")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := security.RequireUnlocked(); err != nil {
		return err
	}
	accounts, err := s.launcherRows(key)
	if err != nil {
		return err
	}
	known := make(map[string]bool, len(accounts))
	for _, a := range accounts {
		known[a.ID] = true
	}
	seen := map[string]bool{}
	for _, id := range order {
		if !known[id] || seen[id] {
			return errors.New("Ordre des comptes invalide. Actualise la liste.")
		}
		seen[id] = true
	}
	if len(seen) != len(known) {
		return errors.New("Ordre des comptes invalide. Actualise la liste.")
	}
	if key == "Steam" {
		return steam.SaveOrder(order)
	}
	return s.core.SaveAccountOrder(key, order)
}

func (s *Service) SetTagColor(key, id, color string) error {
	if !supported(key) || !rgbColor.MatchString(color) {
		return errors.New("Couleur ou plateforme inconnue.")
	}
	return s.exclusive(func() error {
		if err := security.RequireUnlocked(); err != nil {
			return err
		}
		return basic.ChangeTagColor(key, id, color)
	})
}
