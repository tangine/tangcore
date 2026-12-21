//ff:func feature=tangdown type=engine control=sequence
//ff:what TestWrapClosures — tests wrapping compiled closures as fresh-scope rule funcs
package eval

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestWrapClosures(t *testing.T) {
	rules := []ast.InlineRule{{Name: "r"}}
	compiled := map[string]evalFunc{
		"r": func(sc *scope) (float64, any) {
			v, ok := sc.ctx.Get("x")
			if !ok {
				return -1, v
			}
			return 1, v
		},
	}
	out := wrapClosures(rules, compiled)
	if len(out) != 1 {
		t.Fatalf("want 1 wrapped rule, got %d", len(out))
	}
	b, w := out["r"](testCtx(), nil)
	if b != 1 || w != "1" {
		t.Fatalf("wrapped rule should run on a fresh seeded scope, got %v,%v", b, w)
	}
}
