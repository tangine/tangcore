//ff:func feature=tango type=util control=selection
//ff:what nameFormProblem — why a name is malformed (empty, bad UTF-8, control char, stray whitespace), or ""
package validate

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// nameFormProblem returns why name is not a well-formed tango name, or "":
// empty, not valid UTF-8, containing a control character (NUL, newline,
// tab...), leading/trailing whitespace, or a run of consecutive whitespace.
func nameFormProblem(name string) string {
	switch {
	case name == "":
		return "is empty"
	case !utf8.ValidString(name):
		return "is not valid UTF-8"
	case strings.IndexFunc(name, unicode.IsControl) >= 0:
		return "contains a control character"
	case strings.TrimSpace(name) != name:
		return "has leading or trailing whitespace"
	case hasConsecutiveSpace(name):
		return "contains consecutive whitespace"
	default:
		return ""
	}
}
