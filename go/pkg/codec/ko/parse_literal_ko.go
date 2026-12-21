//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what parseLiteralKo — validate one literal value: quoted string, or an unquoted value without stray words
package ko

import (
	"strings"
	"unicode"

	"github.com/tangine/tangcore/go/pkg/diag"
)

// parseLiteralKo reads one literal value (its trailing standalone particles
// already trimmed). A quoted literal `"…"` yields its inner text; only an
// ignored particle may follow the closing quote, attached or spaced (`"VIP"와`,
// `"VIP" 와`), anything else (`"VIP" 만`) is an error. An unquoted literal may not
// hold a backtick, and when it has several words none of them may be Korean: a
// separate Hangul word such as 만, 에게, 보다 is a misplaced particle or operator
// piece, never part of a value (quote the value to keep spaces).
func parseLiteralKo(raw string, line int, path string) (string, error) {
	raw = strings.TrimSpace(raw)
	if value, suffix, ok := quotedLiteralKo(raw); ok {
		rest := strings.TrimSpace(skipParticlesKo(suffix))
		if rest != "" {
			return "", errAtKo(path, line, diag.CodeLiteral, "unexpected text after quoted literal %q: %q", raw[:len(raw)-len(suffix)], suffix)
		}
		return value, nil
	}
	if strings.Contains(raw, "`") {
		return "", errAtKo(path, line, diag.CodeLiteral, "unexpected backtick in literal %q (a backtick name is an operand, not part of a value)", raw)
	}
	words := strings.Fields(raw)
	for _, w := range words {
		if len(words) > 1 && strings.IndexFunc(w, isHangulKo) >= 0 {
			return "", errAtKo(path, line, diag.CodeLiteral, "unquoted literal %q contains the separate word %q; quote the value (\"…\")", raw, w)
		}
	}
	if strings.IndexFunc(raw, unicode.IsControl) >= 0 {
		return "", errAtKo(path, line, diag.CodeLiteral, "literal %q contains a control character", raw)
	}
	return raw, nil
}
