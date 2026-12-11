//ff:func feature=custom type=test control=sequence
//ff:what fileQualifiers — toulmin의 별칭 또는 경로 끝 이름을 찾고, 없으면 빈 값
package custom

import "testing"

func TestFileQualifiers(t *testing.T) {
	f := mustGoFile(t, "p/a.go", "package p\n\nimport (\n\t\"context\"\n\ttm \"github.com/toulminhq/toulmin/go/pkg/toulmin\"\n\t\"fmt\"\n)\n")
	if q := fileQualifiers(f.ast); q != (qualifiers{toulmin: "tm"}) {
		t.Errorf("q = %+v", q)
	}
	g := mustGoFile(t, "p/b.go", "package p\n\nimport \"github.com/toulminhq/toulmin/go/pkg/toulmin\"\n")
	if q := fileQualifiers(g.ast); q != (qualifiers{toulmin: "toulmin"}) {
		t.Errorf("q = %+v", q)
	}
	if q := fileQualifiers(mustGoFile(t, "p/c.go", "package p\n").ast); q != (qualifiers{}) {
		t.Errorf("q = %+v", q)
	}
}
