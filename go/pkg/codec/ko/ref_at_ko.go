//ff:func feature=tangdown type=parser control=sequence
//ff:what refAtKo — the ast.Ref of a name-chain token of an item, with its source span
package ko

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/codec/scan"
)

// refAtKo returns refOfTokKo(t) with Span set to where t is written in it
// (tokSpanKo): the whole `alias`.`name` chain, backticks included.
func refAtKo(it scan.Item, t tokKo) ast.Ref {
	ref := refOfTokKo(t)
	ref.Span = tokSpanKo(it, t)
	return ref
}
