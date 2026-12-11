//ff:func feature=custom type=parser control=iteration dimension=1
//ff:what pkgBuilder.file — 파싱한 파일 하나를 패키지에 더한다(패키지 절 검사, import 기록, I/O 금지·런타임 안전 검사(custom만), 최상위 선언마다 decl)
package custom

// file adds f to the package: its path, its package clause (checked
// against the first file's), its imports, for custom code the I/O rule
// (TSV-011) and the runtime-safety rules (TSV-015 to TSV-020), then every
// top-level declaration in source order.
func (b *pkgBuilder) file(f goFile) {
	b.pkg.Files = append(b.pkg.Files, f.path)
	b.packageClause(f)
	b.imports(f)
	if !b.std {
		b.io(f)
		b.safety(f)
	}
	for _, d := range f.ast.Decls {
		b.decl(f, d)
	}
}
