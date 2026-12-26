package code

import (
	"testing"

	"github.com/zakiverse/zakiverse-api/core/locale"
)

func TestEveryCodeHasEnglishAndThai(t *testing.T) {
	for c, def := range registry {
		for name, loc := range map[string]locale.Locale{"EN": locale.EN, "TH": locale.TH} {
			if def.Message[loc] == "" {
				t.Errorf("%s has no %s message: add // @Locale %s above it, then make gen-code", c, name, name)
			}
		}
	}
}
