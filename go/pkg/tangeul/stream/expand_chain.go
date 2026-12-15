//ff:func feature=tango type=util control=iteration dimension=1
//ff:what expandChain — the canonical pair expansion of a supersede priority chain (head carries Chain)
package stream

import "github.com/toulminhq/tangocore/go/pkg/ast"

// expandChain returns every N[i] supersedes N[j] (i < j) edge of the priority
// chain names in canonical order — the same expansion the parsers produce — with
// a copy of the full chain on the first edge only (TANGEUL §Supersede edges).
// The pairs are walked with one running (i, j) cursor.
func expandChain(names []string) []ast.Supersede {
	n := len(names)
	var out []ast.Supersede
	for i, j := 0, 1; i < n-1; {
		out = append(out, ast.Supersede{Superseder: names[i], Superseded: names[j]})
		j++
		if j == n {
			i, j = i+1, i+2
		}
	}
	if len(out) > 0 {
		out[0].Chain = append([]string(nil), names...)
	}
	return out
}
