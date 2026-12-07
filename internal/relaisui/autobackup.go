package relaisui

import (
	"path/filepath"
	"time"

	"TcNo-Acc-Switcher/internal/backupkeep"
	"TcNo-Acc-Switcher/internal/paths"
	"TcNo-Acc-Switcher/internal/security"
)

const (
	autoPrefix         = "Relais-auto-"
	autoKeep           = 5
	autoInterval       = 7 * 24 * time.Hour
	autoCheckEvery     = 6 * time.Hour
	maxAutoLockMinutes = 240
)

func autoBackupDir() (string, error) {
	root, err := paths.DataRoot()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "Backups", "Auto"), nil
}

// StartAutoBackup checks, shortly after launch and then every few hours while Relais runs,
// whether the weekly backup is due. The file is not password-protected because Relais does not
// store passwords; it sits next to the sessions it copies.
func (s *Service) StartAutoBackup() {
	s.autoBackupOnce.Do(func() {
		go func() {
			time.Sleep(30 * time.Second)
			for {
				s.autoBackupCheck()
				time.Sleep(autoCheckEvery)
			}
		}()
	})
}

func (s *Service) autoBackupCheck() {
	prefs, err := s.Preferences()
	if err != nil || prefs.View == nil || !prefs.View.AutoBackup || backupReady() != nil {
		return
	}
	dir, err := autoBackupDir()
	if err != nil || !backupkeep.Due(backupkeep.Newest(dir, autoPrefix, backupExt), time.Now(), autoInterval) {
		return
	}
	name := autoPrefix + time.Now().Format("2006-01-02_15-04-05") + backupExt
	if err := s.exclusive(func() error { return s.writeBackup(filepath.Join(dir, name), "") }); err == nil {
		backupkeep.Prune(dir, autoPrefix, backupExt, autoKeep)
	}
}

// AutoBackupStatus returns the time of the newest automatic backup (RFC 3339), or an empty string.
func (s *Service) AutoBackupStatus() string {
	if security.AppLocked() {
		return ""
	}
	dir, err := autoBackupDir()
	if err != nil {
		return ""
	}
	if newest := backupkeep.Newest(dir, autoPrefix, backupExt); !newest.IsZero() {
		return newest.UTC().Format(time.RFC3339)
	}
	return ""
}

// Lock locks the app, as the idle timer of the interface asks.
func (s *Service) Lock() error {
	if s.Busy() {
		return nil
	}
	return security.Lock()
}
