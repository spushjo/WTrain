package i18n_test

import (
	"testing"

	"github.com/spushjo/wtrain/internal/i18n"
	"github.com/spushjo/wtrain/internal/web/apierr"
)

func TestErrorKeysExist(t *testing.T) {
	messages, err := i18n.Messages("en-US")
	if err != nil {
		t.Fatalf("loading the en-US catalogue: %v", err)
	}
	for code := range apierr.Statuses {
		key := "api.error." + code
		if messages[key] == "" {
			t.Errorf("envelope code %q has no %s in en-US.json, so the app would show the raw key", code, key)
		}
	}
}
