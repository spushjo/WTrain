// Package i18n loads the translation catalogue that Go shares with the frontend.
package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
)

//go:embed translation/*.json
var translations embed.FS

// Messages returns locale's catalogue with nested groups joined into dotted keys, as vue-i18n reads them.
func Messages(locale string) (map[string]string, error) {
	data, err := translations.ReadFile("translation/" + locale + ".json")
	if err != nil {
		return nil, fmt.Errorf("no translation file for %s: %w", locale, err)
	}
	var tree map[string]any
	if err := json.Unmarshal(data, &tree); err != nil {
		return nil, fmt.Errorf("translation/%s.json: %w", locale, err)
	}
	messages := map[string]string{}
	if err := flatten(tree, "", messages); err != nil {
		return nil, fmt.Errorf("translation/%s.json: %w", locale, err)
	}
	return messages, nil
}

func flatten(group map[string]any, prefix string, into map[string]string) error {
	for name, value := range group {
		switch value := value.(type) {
		case string:
			into[prefix+name] = value
		case map[string]any:
			if err := flatten(value, prefix+name+".", into); err != nil {
				return err
			}
		default:
			return fmt.Errorf("%s%s is neither text nor a group", prefix, name)
		}
	}
	return nil
}
