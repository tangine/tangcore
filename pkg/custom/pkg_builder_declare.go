//ff:func feature=custom type=rule control=sequence
//ff:what pkgBuilder.declare — 패키지 수준 이름 하나를 올린다. 앞서 같은 이름이 있으면 TSV-006(init·_는 여러 번 허용)
package custom

import (
	"fmt"
	"go/ast"
)

// declare records the package-level name id of f. Functions, types,
// variables and constants share one name space across the package's
// files; a name seen before is TSV-006 at the later one (the first is
// kept). init functions and the blank name _ may repeat.
func (b *pkgBuilder) declare(f goFile, id *ast.Ident) {
	if id.Name == "_" || id.Name == "init" {
		return
	}
	at := f.pos(id.Pos())
	if first, ok := b.names[id.Name]; ok {
		b.diags = append(b.diags, newDiagnostic(at, CodeDuplicate, fmt.Sprintf("%s is declared again in %s; first declared at %s:%d:%d", id.Name, b.pkg.Path, first.File, first.Line, first.Col)))
		return
	}
	b.names[id.Name] = at
}
