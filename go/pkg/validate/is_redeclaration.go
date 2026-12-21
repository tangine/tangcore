//ff:func feature=tangdown type=validator control=sequence
//ff:what isRedeclaration — two identifier entries come from the same name of the same kind (a TGV-030 repeat, not a TGV-025 collision)
package validate

import "strings"

// isRedeclaration reports whether entries a and b of two documents come from
// the same name of the same kind — their owners read alike (`case "x"`,
// `endpoint "pay"`, …) — which the package check reports as TGV-030, not as
// an identifier collision. Internal entries are owned by their position
// (`internal entry #1`), not by a name, so two of them are never a
// redeclaration.
func isRedeclaration(a, b goIdentEntry) bool {
	return a.Owner == b.Owner && !strings.HasPrefix(a.Owner, "internal entry")
}
