package relaisui

import (
	"errors"
	"fmt"
	"os"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// Use a stable value name so moving a portable rriSwitcher install updates the
// existing registration. The Windows Run entry is derived from engine settings.
type startupRegistration interface {
	read() (string, error)
	write(string) error
}
type startupEntry struct{ key, name string }

func (e startupEntry) read() (string, error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, e.key, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	defer k.Close()
	value, _, err := k.GetStringValue(e.name)
	if errors.Is(err, registry.ErrNotExist) {
		return "", nil
	}
	return value, err
}
func (e startupEntry) write(command string) error {
	if command == "" {
		k, err := registry.OpenKey(registry.CURRENT_USER, e.key, registry.SET_VALUE)
		if errors.Is(err, registry.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		defer k.Close()
		err = k.DeleteValue(e.name)
		if errors.Is(err, registry.ErrNotExist) {
			return nil
		}
		return err
	}
	k, _, err := registry.CreateKey(registry.CURRENT_USER, e.key, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	return k.SetStringValue(e.name, command)
}
func (s *Service) Autostart() (bool, error) { return s.platform.GetStartTrayWithWindows() }
func (s *Service) SetAutostart(enabled bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	err := s.updateAutostart(enabled)
	if err == nil {
		s.startupWarning = ""
	}
	return err
}
func (s *Service) updateAutostart(enabled bool) error {
	previous, err := s.startup.read()
	if err != nil {
		return err
	}
	command := ""
	if enabled {
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		command = windows.ComposeCommandLine([]string{exe, "-tray"})
	}
	if previous != command {
		if err := s.startup.write(command); err != nil {
			return err
		}
	}
	saved, err := s.Autostart()
	if err == nil && saved != enabled {
		err = s.platform.RecordRelaisAutostart(enabled)
	}
	if err != nil && previous != command {
		if rollback := s.startup.write(previous); rollback != nil {
			return errors.Join(err, rollback)
		}
	}
	return err
}

// ReconcileStartup imports an existing 3.1 registration and repairs its path
// and missing -tray argument after an update.
func ReconcileStartup(s *Service) {
	if err := s.reconcileStartup(); err != nil {
		s.startupWarning = err.Error()
	}
}
func (s *Service) StartupWarning() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.startupWarning
}
func (s *Service) reconcileStartup() error {
	saved, err := s.Autostart()
	if err != nil {
		return err
	}
	cfg, err := s.platform.RelaisPreferences()
	if err != nil {
		return err
	}
	prior, err := s.startup.read()
	if err != nil {
		return err
	}
	if !saved && prior == "" {
		return nil
	}
	if err := s.updateAutostart(saved || (cfg.View == nil && prior != "")); err != nil {
		return fmt.Errorf("Démarrage Windows : %w", err)
	}
	return nil
}
