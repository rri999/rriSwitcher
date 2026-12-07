package relaisui

import "TcNo-Acc-Switcher/internal/i18n"

// TrayLabels returns the notification-area menu texts in the interface language. The French
// sources are the catalog keys, like everywhere else in the interface.
func (s *Service) TrayLabels() (open, quit string) {
	open, quit = "Ouvrir rriSwitcher", "Quitter"
	prefs, err := s.Preferences()
	if err != nil {
		return
	}
	messages, err := i18n.RelaisMessages(prefs.Language)
	if err != nil {
		return
	}
	if v := messages[open]; v != "" {
		open = v
	}
	if v := messages[quit]; v != "" {
		quit = v
	}
	return
}
