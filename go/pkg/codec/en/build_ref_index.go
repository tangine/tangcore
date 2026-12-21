//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what buildRefIndex — index every line-bearing AST element by its source line to a StmtRef
package en

import (
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// buildRefIndex maps each line-bearing terminal AST element to its StmtRef by the
// element's 1-based source line (README contract §2 path table). Subject has no
// Line (Encode assigns it by section position); everything else — See, Definitions
// and their fields, Rules heads, Cases with their require/node/attack/exec slots,
// endpoint and internal declarations, endpoint requires, and endpoint and
// internal do statements (slotKind 3) — is indexed here. The legacy Line-less
// Provides/Internal Runs/Checks are never produced by the parser, so Encode has
// nothing to index for them.
func buildRefIndex(a *ast.Document) map[int]doc.StmtRef {
	idx := make(map[int]doc.StmtRef)
	for i, s := range a.Sees {
		idx[s.Line] = doc.StmtRef{Sec: tangine.SectionSee, Path: []int{i}}
	}
	for di, d := range a.Defs {
		idx[d.Line] = doc.StmtRef{Sec: tangine.SectionDefinitions, Path: []int{di}}
		for fi, f := range d.Fields {
			idx[f.Line] = doc.StmtRef{Sec: tangine.SectionDefinitions, Path: []int{di, fi}}
		}
	}
	for ri, r := range a.Rules {
		idx[r.Line] = doc.StmtRef{Sec: tangine.SectionRules, Path: []int{ri}}
	}
	for i, c := range a.AbstractCases {
		idx[c.Line] = doc.StmtRef{Sec: tangine.SectionCases, Path: []int{i, 0}}
	}
	for ci, c := range a.Cases {
		indexCaseRefs(idx, ci, c)
	}
	for ei, ep := range a.Provides {
		idx[ep.Line] = doc.StmtRef{Sec: tangine.SectionProvides, Path: []int{ei}}
		for si, req := range ep.Requires {
			idx[req.Line] = doc.StmtRef{Sec: tangine.SectionProvides, Path: []int{ei, 0, si}}
		}
		for si, x := range ep.Execs {
			idx[x.Line] = doc.StmtRef{Sec: tangine.SectionProvides, Path: []int{ei, 3, si}}
		}
	}
	for ii, in := range a.Internals {
		idx[in.Line] = doc.StmtRef{Sec: tangine.SectionInternal, Path: []int{ii}}
		for si, x := range in.Execs {
			idx[x.Line] = doc.StmtRef{Sec: tangine.SectionInternal, Path: []int{ii, 3, si}}
		}
	}
	return idx
}
