//ff:func feature=tangdown type=parser control=selection
//ff:what nameProblem — explain why a backtick-quoted name is ill-formed ("" when well-formed)
package parser

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// nameProblem returns why name (the text between a pair of backticks) is not
// a valid TANGEUL name, or "" when it is. A name is non-empty valid UTF-8
// without control characters (NUL, tab, newline, ...), without leading or
// trailing whitespace, and with single spaces between words. Names are
// rejected rather than normalized so the AST name always equals the source.
func nameProblem(name string) string {
	switch {
	case name == "":
		return "empty name"
	case !utf8.ValidString(name):
		return "invalid UTF-8"
	case strings.IndexFunc(name, unicode.IsControl) >= 0:
		return "control character in name"
	case strings.TrimSpace(name) != name:
		return "leading or trailing whitespace in name"
	case strings.Contains(name, "  "):
		return "consecutive spaces in name"
	}
	return ""
}
