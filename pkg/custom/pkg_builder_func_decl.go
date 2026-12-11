//ff:func feature=custom type=parser control=sequence
//ff:what pkgBuilder.funcDecl — 패키지 함수를 이름 중복에 올리고, 처음 보는 이름이면 시그니처 꼴로 가른 종류와 함께 기록한다(메서드는 건너뜀)
package custom

import "go/ast"

// funcDecl handles one function declaration. Methods are not package
// names and cannot be registered in Funcs: they are skipped. A package
// function's name joins the duplicate check, and its first declaration
// is recorded with the kind its signature gives, so finish can resolve
// the Fn of a Funcs entry and find rule and do functions left out of
// Funcs.
func (b *pkgBuilder) funcDecl(f goFile, d *ast.FuncDecl) {
	if d.Recv != nil {
		return
	}
	b.declare(f, d.Name)
	if _, seen := b.fns[d.Name.Name]; seen {
		return
	}
	kind, reason := hostShape(d, fileQualifiers(f.ast))
	fn := topFunc{name: d.Name.Name, kind: kind, reason: reason, pos: f.pos(d.Name.Pos())}
	b.fns[fn.name] = fn
	b.fnList = append(b.fnList, fn)
}
