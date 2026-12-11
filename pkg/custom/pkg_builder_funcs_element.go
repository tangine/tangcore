//ff:func feature=custom type=parser control=sequence
//ff:what pkgBuilder.funcsElement — Funcs 리터럴 원소 하나: 문자열 리터럴 키가 아니면 TSV-007(이름 모름), 값이 FuncEntry 리터럴이 아니면 TSV-007로 이름만 기록, 아니면 entry
package custom

import "go/ast"

// funcsElement reads one element of the Funcs literal of file f. An
// element that is not "key": value with a string literal key is TSV-007
// and its name is unknown (false). An entry value that cannot be read
// (readEntry) is TSV-007 at the key and is recorded by name only, so
// the name still counts as registered. A readable entry goes to entry.
func (b *pkgBuilder) funcsElement(f goFile, el ast.Expr) bool {
	kv, _ := el.(*ast.KeyValueExpr)
	name, ok := "", kv != nil
	if ok {
		name, ok = stringLit(kv.Key)
	}
	if !ok {
		b.diags = append(b.diags, newDiagnostic(f.pos(el.Pos()), CodeFuncsLiteral, "Funcs entry in "+b.pkg.Path+" is not keyed by a string literal (\"Name\": {Fn: Name, Usage: ...})"))
		return false
	}
	at := f.pos(kv.Key.Pos())
	raw, why := readEntry(kv.Value, fileQualifiers(f.ast))
	if why != "" {
		b.pkg.Funcs = append(b.pkg.Funcs, Func{Name: name, Pos: at})
		b.diags = append(b.diags, newDiagnostic(at, CodeFuncsLiteral, "Funcs entry "+name+" "+why))
		return true
	}
	b.entry(name, at, raw)
	return true
}
