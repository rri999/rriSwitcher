package i18n

import (
	"embed"
	"encoding/json"
	"errors"
)

// The French source labels are also the catalog keys. Embed translations so
// the portable executable does not depend on an external Resources directory.
//
//go:embed relais-*.json
var catalogs embed.FS

func SupportsLanguage(lang string) bool {
	switch lang {
	case "fr", "en", "de", "es", "pt", "zh", "ja", "ko", "ru":
		return true
	}
	return false
}

func RelaisMessages(language string) (map[string]string, error) {
	messages := map[string]string{}
	switch language {
	case "fr":
		return messages, nil
	default:
		if !SupportsLanguage(language) {
			return nil, errors.New("Langue inconnue.")
		}
		data, err := catalogs.ReadFile("relais-" + language + ".json")
		if err != nil {
			return nil, err
		}
		err = json.Unmarshal(data, &messages)
		return messages, err
	}
}
