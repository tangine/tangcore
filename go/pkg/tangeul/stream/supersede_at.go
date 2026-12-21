//ff:func feature=tangdown type=util control=sequence
//ff:what supersedeAt — append a supersede edge to case ci with its two node names resolved by Edge Id
package stream

import (
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/ast"
)

// supersedeAt appends a Supersede to case ci and fills its Superseder (src) and
// Superseded (dst) names through deferName, returning the new slot index.
func supersedeAt(d *dec, ci int, src, dst tangine.TID) int {
	si := len(d.ast.Cases[ci].Supersedes)
	d.ast.Cases[ci].Supersedes = append(d.ast.Cases[ci].Supersedes, ast.Supersede{})
	deferName(d, src, "supersede", func(n string) { d.ast.Cases[ci].Supersedes[si].Superseder = n })
	deferName(d, dst, "supersede", func(n string) { d.ast.Cases[ci].Supersedes[si].Superseded = n })
	return si
}
