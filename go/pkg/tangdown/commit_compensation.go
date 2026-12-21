//ff:func feature=tangdown type=engine control=sequence
//ff:what CommitCompensation — discards the current pass's compensation stack on success
package tangdown

import "github.com/tangine/tangine/go/pkg/tangine"

// CommitCompensation discards the armed compensation stack after a successful Run
// pass, so a later Compensate call on the same ctx becomes a no-op.
func CommitCompensation(ctx tangine.Context) {
	ctx.Set(compensationKey, nil)
}
