//ff:func feature=tangdown type=util control=sequence
//ff:what newDec — an initialized Reader state for a document with the given field widths
package stream

import (
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/ast"
)

// newDec builds an initialized Reader state: an empty AST, the document's field
// widths, empty Edge Id and resolution maps, and curCase -1 (outside any case).
func newDec(w tangine.Wire) *dec {
	return &dec{
		ast:       &ast.Document{},
		wire:      w,
		seen:      map[tangine.TID]bool{},
		texts:     map[tangine.TID]string{},
		nodeName:  map[tangine.TID]string{},
		nodeType:  map[tangine.TID]tangine.NodeType{},
		funcRef:   map[tangine.TID]funcInfo{},
		caseByTID: map[tangine.TID]int{},
		epByTID:   map[tangine.TID]int{},
		trByTID:   map[tangine.TID]int{},
		defByTID:  map[tangine.TID]int{},
		curCase:   -1,
	}
}
