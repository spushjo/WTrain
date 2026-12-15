// Package textkey normalizes names into the keys that make them unique (01-domain-model.md, "Conventions").
package textkey

import (
	"strings"
	"unicode"

	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

// Normalize is the name_key of a name: NFKC, full case folding, white space runs as one space, trimmed.
func Normalize(s string) string {
	folded := strings.Map(cherokeeCapital, cases.Fold().String(norm.NFKC.String(s)))
	return strings.Join(strings.Fields(folded), " ")
}

// cherokeeCapital finishes the fold: CaseFolding.txt folds Cherokee to capitals, but x/text v0.45.0
// swaps the two cases, so its output alone is not idempotent (I12-2).
func cherokeeCapital(r rune) rune {
	if unicode.Is(unicode.Cherokee, r) {
		return unicode.ToUpper(r)
	}
	return r
}
