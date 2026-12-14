//ff:func feature=custom type=test control=iteration dimension=1
//ff:what hostShape — rule(float64, deprecated bool)·do(Context, Backing) 꼴(별칭·interface{}·이름 묶음 포함)은 종류, 제네릭·value 꼴·그 밖의 꼴은 종류 없음과 까닭
package custom

import (
	"go/ast"
	"strings"
	"testing"
)

func TestHostShape(t *testing.T) {
	head := "package p\n\nimport (\n\tstd \"context\"\n\ttm \"github.com/toulminhq/toulmin/go/pkg/toulmin\"\n)\n\n"
	cases := []struct {
		decl   string
		kind   Kind
		reason string
	}{
		{"func F(ctx tm.Context, s tm.Backing) (float64, any)", KindRule, ""},
		{"func F(ctx tm.Context, s tm.Backing) (bool, any)", KindRule, ""}, // deprecated, removed at the next cleanup
		{"func F(tm.Context, tm.Backing) (v float64, w interface{})", KindRule, ""},
		{"func F(ctx tm.Context, s tm.Backing) error", KindDo, ""},
		{"func F[T any](ctx tm.Context, s tm.Backing) error", "", "type parameters"},
		{"func F(ctx tm.Context, s tm.Backing) (any, error)", "", "deprecated value"},
		{"func F(ctx tm.Context) error", "", "neither"},
		{"func F(c std.Context, ctx tm.Context, s tm.Backing) (float64, any)", "", "neither"},
		{"func F()", "", "neither"},
	}
	for _, c := range cases {
		f := mustGoFile(t, "p/a.go", head+c.decl+" { panic(0) }\n")
		kind, reason := hostShape(f.ast.Decls[1].(*ast.FuncDecl), fileQualifiers(f.ast))
		if kind != c.kind || (c.reason == "") != (reason == "") || !strings.Contains(reason, c.reason) {
			t.Errorf("%s: %q %q, want %q %q", c.decl, kind, reason, c.kind, c.reason)
		}
	}
}
