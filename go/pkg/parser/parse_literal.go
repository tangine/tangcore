//ff:func feature=tangdown type=parser control=selection
//ff:what parseLiteral — read a definition's literal value: a closed quoted string alone, or an unquoted value without backticks or control characters
package parser

import (
	"strings"
	"unicode"

	"github.com/tangine/tangcore/go/pkg/diag"
)

// parseLiteral reads the literal value of a 'means' definition (the same
// quoting rule as KO parseLiteralKo, TGP-017): a value opening with a double
// quote is a quoted literal — its closing quote must be the last character
// (no text after it) and the quotes are syntax; an unquoted value may not hold
// a backtick (a backtick name is never part of a value) or a control
// character.
func parseLiteral(raw, path string, line int) (string, error) {
	end := strings.LastIndex(raw, `"`)
	switch {
	case strings.HasPrefix(raw, `"`) && end == 0:
		return "", errAt(path, line, diag.CodeLiteral, "unclosed quoted literal %q", raw)
	case strings.HasPrefix(raw, `"`) && end < len(raw)-1:
		return "", errAt(path, line, diag.CodeLiteral, "unexpected text after quoted literal %q: %q", raw[:end+1], raw[end+1:])
	case strings.HasPrefix(raw, `"`):
		return stripLiteralQuotes(raw), nil
	case strings.Contains(raw, "`"):
		return "", errAt(path, line, diag.CodeLiteral, "unexpected backtick in literal %q (a backtick name is an operand, not part of a value)", raw)
	case strings.IndexFunc(raw, unicode.IsControl) >= 0:
		return "", errAt(path, line, diag.CodeLiteral, "literal %q contains a control character", raw)
	}
	return raw, nil
}
