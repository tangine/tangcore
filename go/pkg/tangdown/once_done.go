//ff:func feature=tangdown type=engine control=sequence
//ff:what OnceDone — reports whether a once-guarded do has already fired successfully
package tangdown

import "github.com/tangine/tangine/go/pkg/tangine"

// OnceDone reports whether the once guard identified by key has already been
// marked (via OnceMark) on ctx. Keys follow the codegen convention
// "once:<subject>.<case>.<node>#<n>".
func OnceDone(ctx tangine.Context, key string) bool {
	ctx, key = onceScope(ctx, key)
	v, ok := ctx.Get(key)
	if !ok {
		return false
	}
	done, ok := v.(bool)
	if !ok {
		return false
	}
	return done
}
