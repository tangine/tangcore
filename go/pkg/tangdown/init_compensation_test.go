//ff:func feature=tangdown type=engine control=sequence
//ff:what TestInitCompensation — tests that InitCompensation arms an empty compensation stack
package tangdown

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestInitCompensation(t *testing.T) {
	ctx := tangine.NewContext()
	InitCompensation(ctx)

	st := compensationStackOf(ctx)
	if st == nil {
		t.Fatal("expected compensation stack to be initialized, got nil")
	}
}
