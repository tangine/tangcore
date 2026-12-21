//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what reservedEntries — wraps fixed identifiers as reserved goIdentEntry values with one owner label
package validate

import "fmt"

// reservedEntries turns each identifier in idents into a reserved
// goIdentEntry owned by `<label> "<ident>"` (line 0).
func reservedEntries(label string, idents []string) []goIdentEntry {
	out := make([]goIdentEntry, len(idents))
	for i, id := range idents {
		out[i] = goIdentEntry{Ident: id, Owner: fmt.Sprintf("%s %q", label, id)}
	}
	return out
}
