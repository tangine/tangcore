//ff:func feature=custom type=parser control=iteration dimension=1
//ff:what pkgBuilder.readFuncs — var Funcs의 tangine.Registry 리터럴을 항목마다 읽는다. 리터럴이 아니면 TSV-007. 등록 이름을 다 알았는지 돌려준다
package custom

// readFuncs reads the package's Funcs variable into Package.Funcs, entry
// by entry in source order. A package without Funcs registers nothing,
// and every name is known. A Funcs that is not initialized with a
// <tangine>.Registry{...} literal (the alias of its own file) is TSV-007
// and its names are unknown, as are the names of entries whose key is
// not a string literal. The result is whether every registered name is
// known.
func (b *pkgBuilder) readFuncs() bool {
	if b.funcs == nil {
		return true
	}
	f := b.funcs.file
	lit, ok := registryLit(b.funcs.value, fileQualifiers(f.ast))
	if !ok {
		b.diags = append(b.diags, newDiagnostic(f.pos(b.funcs.name.Pos()), CodeFuncsLiteral, "Funcs in "+b.pkg.Path+" is not initialized with a tangine.Registry{...} composite literal, so its entries cannot be read"))
		return false
	}
	known := true
	for _, el := range lit.Elts {
		known = b.funcsElement(f, el) && known
	}
	return known
}
