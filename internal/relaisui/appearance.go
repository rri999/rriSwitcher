package relaisui

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image/png"
	"regexp"
	"strings"

	"TcNo-Acc-Switcher/internal/platform"
	"TcNo-Acc-Switcher/internal/security"
)

var rgbColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func validateAppearance(a *platform.AccountAppearance) error {
	switch a.Banner {
	case "", "none":
		a.Start, a.End = "", ""
	case "gradient":
		if !rgbColor.MatchString(a.Start) || !rgbColor.MatchString(a.End) {
			return errors.New("Couleurs de dégradé invalides.")
		}
	default:
		return errors.New("Fond inconnu.")
	}
	if a.Portrait == "" {
		return nil
	}
	const prefix = "data:image/png;base64,"
	const side = 160
	invalid := errors.New("Image de profil invalide.")
	raw, ok := strings.CutPrefix(a.Portrait, prefix)
	if !ok || len(raw) > base64.StdEncoding.EncodedLen(side*side*4+4096) {
		return invalid
	}
	data, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return invalid
	}
	config, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width != side || config.Height != side {
		return invalid
	}
	_, err = png.Decode(bytes.NewReader(data))
	if err != nil {
		return invalid
	}
	return nil
}

func (s *Service) SaveAppearance(launcher, id string, value platform.AccountAppearance) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := security.RequireUnlocked(); err != nil {
		return err
	}
	if !supported(launcher) {
		return errors.New("Plateforme indisponible.")
	}
	if err := validateAppearance(&value); err != nil {
		return err
	}
	accounts, err := s.launcherRows(launcher)
	if err != nil {
		return err
	}
	for _, a := range accounts {
		if a.ID == id {
			return s.platform.SetAccountAppearance(launcher, id, value)
		}
	}
	return errors.New("Ce compte est indisponible.")
}
