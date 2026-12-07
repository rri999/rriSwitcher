package i18n

import (
	_ "embed"
	"encoding/json"
	"errors"
)

// The French source labels are also the catalog keys. Embed translations so
// the portable executable does not depend on an external Resources directory.
//
//go:embed relais-en.json
var english []byte

func RelaisMessages(language string) (map[string]string, error) {
	messages := map[string]string{}
	switch language {
	case "fr":
		return messages, nil
	case "en":
		err := json.Unmarshal(english, &messages)
		return messages, err
	default:
		return nil, errors.New("Langue inconnue.")
	}
}
