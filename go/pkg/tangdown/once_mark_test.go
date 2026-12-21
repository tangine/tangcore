//ff:func feature=tangdown type=engine control=sequence
//ff:what TestOnceMark — tests that OnceMark flips OnceDone for its own key while leaving other keys independent
package tangdown

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestOnceMark(t *testing.T) {
	t.Run("ThenDone", func(t *testing.T) {
		ctx := tangine.NewContext()
		key := "once:subj.case.node#0"

		if OnceDone(ctx, key) {
			t.Fatal("expected OnceDone to be false before OnceMark")
		}

		OnceMark(ctx, key)

		if !OnceDone(ctx, key) {
			t.Fatal("expected OnceDone to be true after OnceMark")
		}
	})

	t.Run("KeysAreIndependent", func(t *testing.T) {
		ctx := tangine.NewContext()

		OnceMark(ctx, "once:subj.case.a#0")

		if OnceDone(ctx, "once:subj.case.b#0") {
			t.Fatal("expected an unrelated once key to remain unmarked")
		}
	})
}
