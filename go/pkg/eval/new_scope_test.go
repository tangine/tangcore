//ff:func feature=tangdown type=engine control=sequence
//ff:what TestNewScope — tests fresh-scope seeding of ctx and backing
package eval

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestNewScope(t *testing.T) {
	ctx := testCtx()
	backing := tangine.Backing{&testSpec{Name: "s"}}
	sc := newScope(ctx, backing)
	if sc.ctx != tangine.Context(ctx) {
		t.Fatal("scope ctx not seeded")
	}
	if len(sc.backing) != 1 {
		t.Fatalf("scope backing not seeded: %v", sc.backing)
	}
}
