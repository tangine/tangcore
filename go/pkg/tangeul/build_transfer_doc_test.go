//ff:func feature=tangdown type=util control=sequence
//ff:what buildTransferDoc — the §10 account-transfer Doc fixture (programmatic, tiling spans)
package tangeul

import (
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// buildTransferDoc builds the judgment-only account-transfer Doc of grammar §10
// (Subject, See, two Cases with requires/rules/attacks, and a Provides endpoint
// with requires — cases only judge, and a provides do statement has no stream
// slot) programmatically. Blocks are laid out in document order with sequential
// non-overlapping spans that tile the Source exactly, so VerifyTiling holds. It is
// the shared fixture for Load/Save and the toolchain-roundtrip tests.
func buildTransferDoc() *doc.Doc {
	a := &ast.Document{Package: "p", Subject: "transfer"}
	a.Sees = []ast.See{{Alias: "bank", Package: "bank/core"}, {Alias: "log", Package: "tangdown/log"}}
	a.Cases = []ast.Case{
		{
			Name:     "can withdraw",
			Requires: []ast.Require{{Field: "from account", Type: "Currency"}, {Field: "amount"}},
			Nodes: []ast.Node{
				{Name: "balance sufficient", Role: ast.GeneralRule, Using: &ast.Ref{Alias: "bank", Name: "hasBalance"}},
				{Name: "account frozen", Role: ast.CounterRule, Using: &ast.Ref{Alias: "bank", Name: "isFrozen"}},
			},
			Attacks: []ast.Attack{{Target: "balance sufficient", Attacker: "account frozen"}},
		},
		{
			Name:     "can deposit",
			Requires: []ast.Require{{Field: "to account"}},
			Nodes:    []ast.Node{{Name: "recipient valid", Role: ast.GeneralRule, Using: &ast.Ref{Alias: "bank", Name: "isValidAccount"}}},
		},
	}
	a.Provides = []ast.Endpoint{{
		Name:     "transfer",
		Requires: []ast.Require{{Field: "from account"}, {Field: "to account"}, {Field: "amount"}},
	}}

	var src []byte
	var blocks []doc.Block
	add := func(kind doc.BlockKind, ref doc.StmtRef) {
		off := uint32(len(src))
		src = append(src, '-', '-', '-', '-')
		blocks = append(blocks, doc.Block{Kind: kind, Span: doc.Span{Off: off, Len: 4}, Ref: ref})
	}
	add(doc.SectionBlock, doc.StmtRef{Sec: tangine.SectionSubject})
	add(doc.StmtBlock, doc.StmtRef{Sec: tangine.SectionSubject})
	add(doc.SectionBlock, doc.StmtRef{Sec: tangine.SectionSee})
	add(doc.StmtBlock, doc.StmtRef{Sec: tangine.SectionSee, Path: []int{0}})
	add(doc.StmtBlock, doc.StmtRef{Sec: tangine.SectionSee, Path: []int{1}})
	add(doc.SectionBlock, doc.StmtRef{Sec: tangine.SectionCases})
	add(doc.StmtBlock, doc.StmtRef{Sec: tangine.SectionCases, Path: []int{0}})
	add(doc.StmtBlock, doc.StmtRef{Sec: tangine.SectionCases, Path: []int{0, 0, 0}})
	add(doc.StmtBlock, doc.StmtRef{Sec: tangine.SectionCases, Path: []int{0, 0, 1}})
	add(doc.StmtBlock, doc.StmtRef{Sec: tangine.SectionCases, Path: []int{0, 1, 0}})
	add(doc.StmtBlock, doc.StmtRef{Sec: tangine.SectionCases, Path: []int{0, 1, 1}})
	add(doc.StmtBlock, doc.StmtRef{Sec: tangine.SectionCases, Path: []int{0, 2, 0}})
	add(doc.StmtBlock, doc.StmtRef{Sec: tangine.SectionCases, Path: []int{1}})
	add(doc.StmtBlock, doc.StmtRef{Sec: tangine.SectionCases, Path: []int{1, 0, 0}})
	add(doc.StmtBlock, doc.StmtRef{Sec: tangine.SectionCases, Path: []int{1, 1, 0}})
	add(doc.SectionBlock, doc.StmtRef{Sec: tangine.SectionProvides})
	add(doc.StmtBlock, doc.StmtRef{Sec: tangine.SectionProvides, Path: []int{0}})
	add(doc.StmtBlock, doc.StmtRef{Sec: tangine.SectionProvides, Path: []int{0, 0, 0}})
	add(doc.StmtBlock, doc.StmtRef{Sec: tangine.SectionProvides, Path: []int{0, 0, 1}})
	add(doc.StmtBlock, doc.StmtRef{Sec: tangine.SectionProvides, Path: []int{0, 0, 2}})

	return &doc.Doc{AST: a, Source: src, Blocks: blocks}
}
