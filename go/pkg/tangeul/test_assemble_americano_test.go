//ff:func feature=tangdown type=util control=sequence
//ff:what assembleAmericanoDoc — flat Block tiling for americano.md paired with its parsed AST
package tangeul

import (
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// assembleAmericanoDoc lays out the Blocks for americano.md: Subject, two See
// aliases (arm, sensor), one const Definition, four brew-chain cases, a Provides
// endpoint with five do statements, and an Internal `every` trigger. It exists
// only so TestAmericanoExcluded can drive Save into the endpoint's do statements,
// which the stream Writer rejects (no TOULMIN slot), which is why americano has
// no golden. Every block gets a 4-byte placeholder span tiling the Source exactly.
func assembleAmericanoDoc(a *ast.Document) *doc.Doc {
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
	add(doc.SectionBlock, sr(tangine.SectionDefinitions))
	add(doc.StmtBlock, sr(tangine.SectionDefinitions, 0))
	add(doc.SectionBlock, sr(tangine.SectionCases))
	add(doc.StmtBlock, sr(tangine.SectionCases, 0))
	add(doc.StmtBlock, sr(tangine.SectionCases, 0, 1, 0))
	add(doc.StmtBlock, sr(tangine.SectionCases, 0, 1, 1))
	add(doc.StmtBlock, sr(tangine.SectionCases, 0, 2, 0))
	add(doc.StmtBlock, sr(tangine.SectionCases, 1))
	add(doc.StmtBlock, sr(tangine.SectionCases, 1, 1, 0))
	add(doc.StmtBlock, sr(tangine.SectionCases, 2))
	add(doc.StmtBlock, sr(tangine.SectionCases, 2, 1, 0))
	add(doc.StmtBlock, sr(tangine.SectionCases, 3))
	add(doc.StmtBlock, sr(tangine.SectionCases, 3, 1, 0))
	add(doc.StmtBlock, sr(tangine.SectionCases, 3, 1, 1))
	add(doc.StmtBlock, sr(tangine.SectionCases, 3, 2, 0))
	add(doc.SectionBlock, sr(tangine.SectionProvides))
	add(doc.StmtBlock, sr(tangine.SectionProvides, 0))
	add(doc.StmtBlock, sr(tangine.SectionProvides, 0, 3, 0))
	add(doc.StmtBlock, sr(tangine.SectionProvides, 0, 3, 1))
	add(doc.StmtBlock, sr(tangine.SectionProvides, 0, 3, 2))
	add(doc.StmtBlock, sr(tangine.SectionProvides, 0, 3, 3))
	add(doc.StmtBlock, sr(tangine.SectionProvides, 0, 3, 4))
	add(doc.SectionBlock, sr(tangine.SectionInternal))
	add(doc.StmtBlock, sr(tangine.SectionInternal, 0))
	add(doc.StmtBlock, sr(tangine.SectionInternal, 0, 3, 0))

	return &doc.Doc{AST: a, Source: src, Blocks: blocks, Locale: "en"}
}
