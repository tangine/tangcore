//ff:func feature=custom type=rule control=sequence
//ff:what pkgBuilder.packageClause — 패키지 절을 본다: main이면 TSV-003, 첫 파일의 이름과 다르면 TSV-001, 첫 파일이면 패키지 이름으로
package custom

// packageClause checks the package clause of f. package main cannot be
// imported (TSV-003). The first file sets the package name; a later file
// with another name is TSV-001 at its clause.
func (b *pkgBuilder) packageClause(f goFile) {
	name := f.ast.Name.Name
	at := f.pos(f.ast.Name.Pos())
	if name == "main" {
		b.diags = append(b.diags, newDiagnostic(at, CodePackageMain, "package main cannot be imported, so its host functions can never be called"))
	}
	if b.pkg.Name == "" {
		b.pkg.Name = name
		return
	}
	if name != b.pkg.Name {
		b.diags = append(b.diags, newDiagnostic(at, CodePackageName, "package "+name+" differs from package "+b.pkg.Name+" of the other files in "+b.pkg.Path))
	}
}
