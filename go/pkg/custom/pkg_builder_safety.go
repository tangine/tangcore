//ff:func feature=custom type=rule control=iteration dimension=1
//ff:what pkgBuilder.safety — 커스텀 파일의 함수 본문마다 런타임 안전 규칙(TSV-015~TSV-020)을 돌린다. yongl import 생성 파일·init·본문 없는 선언은 건너뛴다
package custom

import "go/ast"

// safety runs the runtime-safety rules of custom code (the old yongol
// PRV rules on preserved files) on every function body of f, methods
// included: panic (TSV-015), a single-value assertion on a Context or
// Backing value (TSV-016), a dropped Unmarshal error (TSV-017), [0]
// without a length guard (TSV-018), a field of a pointer map element
// (TSV-019) and a field of a Get or Find result (TSV-020). A client yongl
// import generated is skipped, as for TSV-011, and so are init functions
// (they may panic on a broken setup) and declarations without a body.
func (b *pkgBuilder) safety(f goFile) {
	if f.generated() {
		return
	}
	q := fileQualifiers(f.ast)
	for _, decl := range f.ast.Decls {
		d, ok := decl.(*ast.FuncDecl)
		if !ok || d.Body == nil || d.Recv == nil && d.Name.Name == "init" {
			continue
		}
		b.panics(f, d, q)
		b.contextAsserts(f, d, q)
		b.unmarshals(f, d.Body)
		b.firstIndexes(f, d)
		b.mapDerefs(f, d)
		b.getDerefs(f, d.Body)
	}
}
