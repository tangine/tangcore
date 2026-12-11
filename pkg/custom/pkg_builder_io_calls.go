//ff:func feature=custom type=rule control=iteration dimension=1
//ff:what pkgBuilder.ioCalls — 파일에서 os를 부르는 이름(별칭 포함)으로 쓴 파일 함수(osFileFuncs)마다 TSV-011
package custom

import (
	"fmt"
	"go/ast"
	"slices"
)

// ioCalls reports every use of a file function of package os in f
// (TSV-011): a selector <name>.<Func> where name is one of osNames, the
// names f imports os by, and Func is in osFileFuncs. A use without a call
// (passing os.ReadFile as a value) is the same I/O and is reported too.
// Without go/types a local variable that shadows the os name is not told
// apart.
func (b *pkgBuilder) ioCalls(f goFile, osNames []string) {
	ast.Inspect(f.ast, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok || !osFileFuncs[sel.Sel.Name] {
			return true
		}
		if x, ok := sel.X.(*ast.Ident); ok && slices.Contains(osNames, x.Name) {
			b.diags = append(b.diags, newDiagnostic(f.pos(sel.Pos()), CodeIO, fmt.Sprintf("%s calls os.%s, which does file I/O; %s", b.pkg.Path, sel.Sel.Name, ioRoute)))
		}
		return true
	})
}
