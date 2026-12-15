//ff:func feature=tango type=parser control=sequence
//ff:what supersedeAtKo — the supersede edge between two name tokens of an item, with its position and name spans
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

// supersedeAtKo returns the edge in which superseder (a name token of it)
// supersedes superseded, with their spans and the statement position of it.
func supersedeAtKo(superseder, superseded tokKo, it scan.Item) ast.Supersede {
	s := ast.Supersede{Superseder: superseder.Parts[0], Superseded: superseded.Parts[0],
		SupersederSpan: tokSpanKo(it, superseder), SupersededSpan: tokSpanKo(it, superseded)}
	s.Line, s.Col, s.EndLine, s.EndCol = stmtPosKo(it)
	return s
}
