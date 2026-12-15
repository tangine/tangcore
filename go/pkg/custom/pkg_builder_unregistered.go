//ff:func feature=custom type=rule control=iteration dimension=1
//ff:what pkgBuilder.unregistered — rule·do 꼴의 공개 패키지 함수가 Funcs에 없으면 TSV-010(Funcs가 없는 패키지도)
package custom

import (
	"go/ast"
	"slices"

	"github.com/toulminhq/tangocore/go/internal/check"
)

// unregistered reports every exported package function with a rule or
// do signature whose name is not a Funcs entry (toulmin R2, the half
// Registry.Check reports as "missing from Funcs"). A package without
// Funcs registers nothing. Other exported functions are helpers.
func (b *pkgBuilder) unregistered() {
	for _, fn := range b.fnList {
		if !contract(check.CheckingMissingregistration, map[string]any{"host": fn.kind != "", "exported": ast.IsExported(fn.name), "registered": slices.ContainsFunc(b.pkg.Funcs, func(e Func) bool { return e.Name == fn.name })}) {
			continue
		}
		b.diags = append(b.diags, newDiagnostic(fn.pos, CodeUnregistered, "exported "+string(fn.kind)+" function "+fn.name+" is not in var Funcs of "+b.pkg.Path+"; TANGO calls only the functions registered there"))
	}
}
