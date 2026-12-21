//ff:func feature=tangdown type=engine control=sequence
//ff:what TestCommitCompensation — tests that CommitCompensation makes Compensate a no-op and tolerates a missing InitCompensation call
package tangdown

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestCommitCompensation(t *testing.T) {
	t.Run("MakesCompensateNoop", func(t *testing.T) {
		ctx := tangine.NewContext()
		InitCompensation(ctx)

		ran := false
		PushCompensation(ctx, func() error { ran = true; return nil })

		CommitCompensation(ctx)

		if err := Compensate(ctx); err != nil {
			t.Fatalf("expected nil error after commit, got %v", err)
		}
		if ran {
			t.Fatal("expected committed compensation to not run")
		}
	})

	t.Run("WithoutInitDoesNotPanic", func(t *testing.T) {
		ctx := tangine.NewContext()

		CommitCompensation(ctx)
	})
}
