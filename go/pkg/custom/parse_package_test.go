//ff:func feature=custom type=test control=sequence
//ff:what parsePackage — 파일을 이름 순으로 채워 참조 경로·이름·파일·Funcs 항목을 만들고, 읽기·문법 진단과 패키지 진단(Funcs 검사 포함)을 함께 돌려준다
package custom

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestParsePackage(t *testing.T) {
	const tm = "import \"github.com/toulminhq/toulmin/go/pkg/toulmin\"\n\n"
	dir := writeTree(t, map[string]string{
		"a.go": "package stripe\n\n" + tm + "var Funcs = toulmin.Registry{\"Charge\": {Fn: Charge}}\n\nfunc Amount() int { return 1 }\n",
		"b.go": "package stripe\n\nimport 5\n",
		"c.go": "package other\n\n" + tm + "func Charge(ctx toulmin.Context, s toulmin.Backing) error { ctx.Set(\"k\", 1); return nil }\n\nfunc Refund(ctx toulmin.Context, s toulmin.Backing) error { ctx.Set(\"k\", 1); return nil }\n",
	})
	paths := []string{filepath.Join(dir, "a.go"), filepath.Join(dir, "b.go"), filepath.Join(dir, "c.go")}
	pkg, diags := parsePackage(target{layout: true}, dir, "pay/stripe", paths)
	if pkg.Path != "internal/pay/stripe" || pkg.Dir != dir || pkg.Name != "stripe" || len(pkg.Files) != 2 || len(pkg.Funcs) != 1 || pkg.Funcs[0].Kind != KindDo {
		t.Errorf("pkg = %+v", pkg)
	}
	want := []string{"b.go:3:8 " + CodeSyntax, "c.go:1:9 " + CodePackageName, "c.go:7:6 " + CodeUnregistered}
	if got := diagCodes(dir, diags); !slices.Equal(got, want) {
		t.Errorf("diags = %v, want %v", got, want)
	}
}
