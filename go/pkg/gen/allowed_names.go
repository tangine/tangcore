//ff:func feature=tangdown type=util control=sequence
//ff:what allowedNames — joins names for an error message, "none" when empty
package gen

import "strings"

// allowedNames joins names with ", " or returns "none" when there are none.
func allowedNames(names []string) string {
	if len(names) == 0 {
		return "none"
	}
	return strings.Join(names, ", ")
}
