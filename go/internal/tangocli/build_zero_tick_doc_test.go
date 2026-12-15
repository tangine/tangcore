//ff:func feature=cli type=command control=sequence
//ff:what buildZeroTickDoc — a valid Doc whose bodiless `every 7:00` Internal trigger gen refuses
package tangocli

import (
	"github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
)

// buildZeroTickDoc builds a Doc that validates but that gen refuses: its
// `every 7:00` Internal trigger is a time-of-day schedule (validate only warns). Internal do
// statements cannot be saved to a .geul, so the trigger has no body.
func buildZeroTickDoc() *doc.Doc {
	a := &ast.Document{Package: "p", Subject: "tick"}
	a.Cases = []ast.Case{{Name: "c", Nodes: []ast.Node{{Name: "a", Role: ast.GeneralRule}}}}
	a.Internals = []ast.Internal{{Kind: ast.EveryTick, Interval: "7:00"}}

	var src []byte
	var blocks []doc.Block
	add := func(kind doc.BlockKind, ref doc.StmtRef) {
		off := uint32(len(src))
		src = append(src, '-', '-', '-', '-')
		blocks = append(blocks, doc.Block{Kind: kind, Span: doc.Span{Off: off, Len: 4}, Ref: ref})
	}
	add(doc.SectionBlock, doc.StmtRef{Sec: toulmin.SectionSubject})
	add(doc.StmtBlock, doc.StmtRef{Sec: toulmin.SectionSubject})
	add(doc.SectionBlock, doc.StmtRef{Sec: toulmin.SectionCases})
	add(doc.StmtBlock, doc.StmtRef{Sec: toulmin.SectionCases, Path: []int{0}})
	add(doc.StmtBlock, doc.StmtRef{Sec: toulmin.SectionCases, Path: []int{0, 1, 0}})
	add(doc.SectionBlock, doc.StmtRef{Sec: toulmin.SectionInternal})
	add(doc.StmtBlock, doc.StmtRef{Sec: toulmin.SectionInternal, Path: []int{0}})

	return &doc.Doc{AST: a, Source: src, Blocks: blocks, Locale: "en"}
}
