//ff:func feature=tango type=engine control=sequence
//ff:what TestNewScope — tests fresh-scope seeding of ctx and specs
package eval

import (
	"testing"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func TestNewScope(t *testing.T) {
	ctx := testCtx()
	specs := toulmin.Specs{&testSpec{Name: "s"}}
	sc := newScope(ctx, specs)
	if sc.ctx != toulmin.Context(ctx) {
		t.Fatal("scope ctx not seeded")
	}
	if len(sc.specs) != 1 {
		t.Fatalf("scope specs not seeded: %v", sc.specs)
	}
}
