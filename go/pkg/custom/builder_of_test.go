//ff:func feature=custom type=test-helper control=sequence
//ff:what builderOf — 시험용: toulmin을 import하는 Go 원문(p/a.go)을 파싱해 빈 pkgBuilder에 파일로 더한다(finish 전)
package custom

import "testing"

// builderOf parses body after a package clause and a toulmin import
// (aliased tm) as p/a.go and adds it to a new builder, before finish.
// body starts on line 5.
func builderOf(t *testing.T, body string) (*pkgBuilder, goFile) {
	t.Helper()
	f := mustGoFile(t, "p/a.go", "package p\n\nimport tm \"github.com/toulminhq/toulmin/go/pkg/toulmin\"\n\n"+body)
	b := newBuilder()
	b.file(f)
	return b, f
}
