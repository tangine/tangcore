//ff:func feature=tangdown type=engine control=sequence
//ff:what TestCommitCompensation_Direct — tests CommitCompensation sets the compensation key to nil
package tangdown

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestCommitCompensation_Direct(t *testing.T) {
	ctx := tangine.NewContext()
	CommitCompensation(ctx)

	v, ok := ctx.Get(compensationKey)
	if !ok {
		t.Fatal("expected compensationKey to be set")
	}
	if v != nil {
		t.Errorf("expected nil value, got %v", v)
	}
}
