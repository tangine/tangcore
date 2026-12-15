//ff:func feature=tango type=parser control=sequence
//ff:what defPosKo — sets a definition's statement position and the span of its name token
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

// defPosKo returns d with the statement position of it (stmtPosKo) and
// NameSpan set to where name, the definition's backtick name, is written.
func defPosKo(d ast.Definition, it scan.Item, name tokKo) ast.Definition {
	d.Line, d.Col, d.EndLine, d.EndCol = stmtPosKo(it)
	d.NameSpan = tokSpanKo(it, name)
	return d
}
