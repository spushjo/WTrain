package textkey

import "testing"

func TestNormalize(t *testing.T) {
	t.Run("case_width_and_space", func(t *testing.T) {
		for _, tc := range []struct{ name, in, want string }{
			{"plain", "Pull-up", "pull-up"},
			{"padding_and_upper_case", "  pull-UP ", "pull-up"},
			{"inner_runs_of_any_white_space", "Bar\t \u00a0dip", "bar dip"},
			{"full_width_letters", "ＰＵＬＬ-ＵＰ", "pull-up"},
			{"full_case_folding", "STRAẞE", "strasse"},
			// CaseFolding.txt folds Cherokee to its capitals, the reverse of other scripts.
			{"cherokee_folds_to_capitals", "\u13cb\uab9b", "\u13cb\u13cb"},
			// U+2011 is only compatibility-equal to U+2010, never to the ASCII hyphen-minus.
			{"non_breaking_hyphen_stays_a_hyphen", "PULL\u2011UP", "pull\u2010up"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				if got := Normalize(tc.in); got != tc.want {
					t.Errorf("Normalize(%q) = %q, want %q: names that differ only in case, width or spacing must share one key", tc.in, got, tc.want)
				}
			})
		}
	})
}
