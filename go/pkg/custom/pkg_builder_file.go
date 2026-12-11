//ff:func feature=custom type=parser control=iteration dimension=1
//ff:what pkgBuilder.file — 파싱한 파일 하나를 패키지에 더한다(패키지 절 검사, import 기록, I/O 금지 검사, 최상위 선언마다 decl)
package custom

// file adds f to the package: its path, its package clause (checked
// against the first file's), its imports, the I/O rule (TSV-011), then every top-level
// declaration in source order.
func (b *pkgBuilder) file(f goFile) {
	b.pkg.Files = append(b.pkg.Files, f.path)
	b.packageClause(f)
	b.imports(f)
	if !b.std {
		b.io(f)
	}
	for _, d := range f.ast.Decls {
		b.decl(f, d)
	}
}
