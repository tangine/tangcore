//ff:func feature=tango type=engine control=sequence
//ff:what CommitCompensation — discards the current pass's compensation stack on success
package tango

import "github.com/toulminhq/toulmin/go/pkg/toulmin"

// CommitCompensation discards the armed compensation stack after a successful Run
// pass, so a later Compensate call on the same ctx becomes a no-op.
func CommitCompensation(ctx toulmin.Context) {
	ctx.Set(compensationKey, nil)
}
