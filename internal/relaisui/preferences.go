package relaisui

import (
	"TcNo-Acc-Switcher/internal/i18n"
	"TcNo-Acc-Switcher/internal/platform"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/w32"
)

type Preferences = platform.RelaisPreferences

func readPreferences(root string) (Preferences, error) {
	var prefs Preferences
	data, err := os.ReadFile(filepath.Join(root, "relais-preferences.json"))
	if err == nil {
		err = json.Unmarshal(data, &prefs)
		return prefs, err
	}
	if !errors.Is(err, os.ErrNotExist) {
		return prefs, err
	}
	for _, old := range []string{"window-theme", filepath.Join("Interface", "theme")} {
		if choice, e := os.ReadFile(filepath.Join(root, old)); e == nil {
			prefs.Theme = string(choice)
			break
		}
	}
	return prefs, nil
}
func (s *Service) Preferences() (Preferences, error) {
	if prefs, err := s.platform.RelaisPreferences(); err != nil || prefs.View != nil {
		return prefs, err
	}
	root, err := platform.ResolveExeDir()
	if err != nil {
		return Preferences{}, err
	}
	return readPreferences(root)
}
func (s *Service) SavePreferences(p Preferences) error {
	if (p.Theme != "light" && p.Theme != "dark" && p.Theme != "system" && p.Theme != "oled") ||
		(p.Language != "fr" && p.Language != "en") || (p.Size != "small" && p.Size != "normal" && p.Size != "large") {
		return errors.New("Préférences inconnues.")
	}
	if p.View == nil || p.View.AutoLockMinutes < 0 || p.View.AutoLockMinutes > maxAutoLockMinutes {
		return errors.New("Préférences inconnues.")
	}
	if err := s.platform.SaveRelaisPreferences(p); err != nil {
		return err
	}
	s.applyTrayPreference(p)
	return nil
}

// ObserveTrayMode installs the native callback before the application starts.
func ObserveTrayMode(s *Service, changed func(bool)) { s.trayChanged = changed }
func TrayEnabled(p Preferences) bool                 { return p.View == nil || !p.View.TrayDisabled }
func (s *Service) applyTrayPreference(p Preferences) {
	if s.trayChanged != nil && p.View != nil {
		s.trayChanged(TrayEnabled(p))
	}
}
func StartupTheme(prefs Preferences) application.Theme {
	dark := prefs.Theme != "light"
	if prefs.Theme == "system" {
		dark = w32.IsCurrentlyDarkMode()
	}
	if dark {
		return application.Dark
	}
	return application.Light
}

// Wails selects WindowsWindow.Theme on creation. Use its native theme helper
// on the existing HWND to keep a running session and its dialog intact.
func (s *Service) ApplyTheme(choice string) error {
	if choice != "dark" && choice != "light" && choice != "system" && choice != "oled" {
		return errors.New("Thème inconnu.")
	}
	window, ok := application.Get().Window.GetByName("relais")
	if !ok {
		return errors.New("Fenêtre indisponible.")
	}
	dark := choice == "oled" || choice == "dark" || choice == "system" && w32.IsCurrentlyDarkMode()
	if !w32.IsCurrentlyHighContrastMode() {
		w32.SetTheme(uintptr(window.NativeWindow()), dark)
	}
	if choice == "oled" {
		window.SetBackgroundColour(application.NewRGB(0, 0, 0))
	} else if dark {
		window.SetBackgroundColour(application.NewRGB(22, 24, 26))
	} else {
		window.SetBackgroundColour(application.NewRGB(248, 248, 245))
	}
	return nil
}

func (s *Service) Messages(language string) (map[string]string, error) {
	return i18n.RelaisMessages(language)
}
