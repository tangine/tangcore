//ff:func feature=tangdown type=util control=selection
//ff:what nameFormProblem — why a name is malformed (empty, bad UTF-8, control char, stray whitespace), or ""
package validate

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/tangine/tangcore/go/internal/check"
)

// nameFormProblem returns why name is not a well-formed tangdown name, or "":
// empty, not valid UTF-8, containing a control character (NUL, newline,
// tab...), leading/trailing whitespace, or a run of consecutive whitespace.
func nameFormProblem(name string) string {
	switch {
	case violates(check.CheckingEmptyname, map[string]any{"name": name}):
		return "is empty"
	case violates(check.CheckingMalformedname, map[string]any{"utf8": utf8.ValidString(name)}):
		return "is not valid UTF-8"
	case violates(check.CheckingControlname, map[string]any{"control": strings.IndexFunc(name, unicode.IsControl) >= 0}):
		return "contains a control character"
	case violates(check.CheckingPaddedname, map[string]any{"name": name, "trimmed": strings.TrimSpace(name)}):
		return "has leading or trailing whitespace"
	case violates(check.CheckingSpacedname, map[string]any{"consecutive": hasConsecutiveSpace(name)}):
		return "contains consecutive whitespace"
	default:
		return ""
	}
}
