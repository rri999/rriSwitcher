package i18n

import (
	"testing"

	"TcNo-Acc-Switcher/internal/backupcrypt"
	"TcNo-Acc-Switcher/internal/flowerror"
)

// Messages written in Go reach the interface as French sources: each needs an English entry.
func TestGoMessagesAreTranslated(t *testing.T) {
	messages, err := RelaisMessages("en")
	if err != nil {
		t.Fatal(err)
	}
	for _, source := range []string{
		flowerror.Locked, flowerror.Denied, flowerror.Incomplete, flowerror.Slow, flowerror.Registry,
		backupcrypt.ErrPassword.Error(),
		"Cette sauvegarde est chiffrée : saisissez son mot de passe.",
		"Ouvrir rriSwitcher", "Quitter",
	} {
		if messages[source] == "" {
			t.Errorf("traduction anglaise absente : %q", source)
		}
	}
}

func TestUnknownLanguage(t *testing.T) {
	if _, err := RelaisMessages("de"); err == nil {
		t.Fatal("une langue inconnue doit être refusée")
	}
	if m, err := RelaisMessages("fr"); err != nil || len(m) != 0 {
		t.Fatal("le français n’a pas de catalogue")
	}
}
