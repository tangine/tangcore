//ff:func feature=tangdown type=engine control=sequence
//ff:what OnceMark — marks a once guard as fired, consumed only after a successful action
package tangdown

import "github.com/tangine/tangine/go/pkg/tangine"

// OnceMark marks the once guard identified by key as fired. Callers (codegen'd
// RunOn handlers) must call this only after the guarded action has succeeded,
// so a failed or certainty-gated attempt is retried on the next tick.
func OnceMark(ctx tangine.Context, key string) {
	ctx, key = onceScope(ctx, key)
	ctx.Set(key, true)
}
