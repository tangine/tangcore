//ff:func feature=tangdown type=util control=sequence
//ff:what assembleAccessDoc — flat Block tiling for access.md paired with its parsed AST
package tangeul

import (
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// assembleAccessDoc lays out the Blocks for the judgment-only form of access.md
// (judgmentOnly: the provides do statements removed, since the stream has no slot
// for them) in declaration order: Subject, two See aliases, a Cases section with
// `can access` (1 require, 3 rule nodes, 2 don't-attacks), and a Provides
// endpoint (1 require). Each block gets a 4-byte placeholder span that tiles the
// Source exactly. The AST a is carried unchanged so the reloaded stream matches
// it.
func assembleAccessDoc(a *ast.Document) *doc.Doc {
	var src []byte
	var blocks []doc.Block
	add := func(kind doc.BlockKind, ref doc.StmtRef) {
		off := uint32(len(src))
		src = append(src, '-', '-', '-', '-')
		blocks = append(blocks, doc.Block{Kind: kind, Span: doc.Span{Off: off, Len: 4}, Ref: ref})
	}
	sr := func(sec tangine.SectionCode, p ...int) doc.StmtRef { return doc.StmtRef{Sec: sec, Path: p} }

	add(doc.SectionBlock, sr(tangine.SectionSubject))
	add(doc.StmtBlock, sr(tangine.SectionSubject))
	add(doc.SectionBlock, sr(tangine.SectionSee))
	add(doc.StmtBlock, sr(tangine.SectionSee, 0))
	add(doc.StmtBlock, sr(tangine.SectionSee, 1))
	add(doc.SectionBlock, sr(tangine.SectionCases))
	add(doc.StmtBlock, sr(tangine.SectionCases, 0))
	add(doc.StmtBlock, sr(tangine.SectionCases, 0, 0, 0))
	add(doc.StmtBlock, sr(tangine.SectionCases, 0, 1, 0))
	add(doc.StmtBlock, sr(tangine.SectionCases, 0, 1, 1))
	add(doc.StmtBlock, sr(tangine.SectionCases, 0, 1, 2))
	add(doc.StmtBlock, sr(tangine.SectionCases, 0, 2, 0))
	add(doc.StmtBlock, sr(tangine.SectionCases, 0, 2, 1))
	add(doc.SectionBlock, sr(tangine.SectionProvides))
	add(doc.StmtBlock, sr(tangine.SectionProvides, 0))
	add(doc.StmtBlock, sr(tangine.SectionProvides, 0, 0, 0))

	return &doc.Doc{AST: a, Source: src, Blocks: blocks, Locale: "en"}
}
