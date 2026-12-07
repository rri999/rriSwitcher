// Package flowerror turns the engine's technical errors into messages that say what to do.
// The texts are fixed so the interface can translate them like its other messages.
package flowerror

import (
	"errors"
	"strings"
)

// Messages are exported so the English catalog can be checked against them.
const (
	Locked     = "Un fichier de session est encore utilisé par le lanceur. Fermez-le complètement (barre des tâches et zone de notification), puis réessayez."
	Denied     = "Windows a refusé l’accès à un fichier de session. Fermez le lanceur puis réessayez ; si le problème persiste, lancez rriSwitcher en tant qu’administrateur."
	Incomplete = "La session enregistrée est incomplète. Connectez-vous au compte dans le lanceur, puis utilisez « Reconnecter »."
	Slow       = "Le lanceur ne s’est pas fermé à temps. Fermez-le vous-même, puis réessayez."
	Registry   = "rriSwitcher n’a pas pu lire ou écrire le registre Windows. Relancez rriSwitcher en tant qu’administrateur."
)

type explained struct {
	text  string
	cause error
}

func (e *explained) Error() string { return e.text }
func (e *explained) Unwrap() error { return e.cause }

// Explain returns an error with an actionable message when err matches a known failure, keeping
// the original reachable through errors.Unwrap. Other errors are returned unchanged.
func Explain(err error) error {
	if err == nil {
		return nil
	}
	var already *explained
	if errors.As(err, &already) {
		return err
	}
	text := strings.ToLower(err.Error())
	has := func(parts ...string) bool {
		for _, p := range parts {
			if strings.Contains(text, p) {
				return true
			}
		}
		return false
	}
	switch {
	case has("used by another process", "sharing violation"):
		return &explained{Locked, err}
	case has("login file not found", "restore source not found", "is incomplete", "reg.json"):
		return &explained{Incomplete, err}
	case has("registry"):
		if has("access is denied", "permission denied", "administrator") {
			return &explained{Registry, err}
		}
	case has("access is denied", "permission denied", "administrator"):
		return &explained{Denied, err}
	case has("timed out", "timeout", "did not close", "deadline exceeded"):
		return &explained{Slow, err}
	}
	return err
}
