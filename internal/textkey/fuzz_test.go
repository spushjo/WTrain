package textkey

import "testing"

// FuzzNormalizeKey holds that a key is its own key, so a stored name_key never changes when normalized again.
func FuzzNormalizeKey(f *testing.F) {
	for _, seed := range []string{"Pull-up", "  pull-UP ", "PULL\u2011UP", "ＰＵＬＬ", "STRAẞE", "ǰ", "a\u0345", " \u0301x", "\xff"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, s string) {
		key := Normalize(s)
		if again := Normalize(key); again != key {
			t.Errorf("Normalize(%q) = %q, but normalizing that again gives %q", s, key, again)
		}
	})
}
