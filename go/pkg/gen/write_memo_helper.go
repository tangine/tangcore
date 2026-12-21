//ff:func feature=tangdown type=codegen control=sequence
//ff:what writeMemoHelper — writes the per-execution rule result memo (tangdownMemoKey, tangdownMemoScope, tangdownMemo)

//go:build ignore

package gen

import "strings"

// writeMemoHelper writes the rule result memo the tangdownRule* wrappers
// (renderMemoWrapper) and the do funcs (writeDoBody) share:
//
//   - tangdownMemoKey is the ctx key the memo of the running execution lives
//     under (a map[string][2]any, builtin types only, so generated packages
//     calling each other's rules within one execution share it);
//   - tangdownMemoScope opens a fresh memo for one endpoint/internal execution
//     and returns the func that restores the previous value, so a nested
//     execution gets its own memo and the memo never outlives the execution
//     (a graph evaluated outside an execution calls its rules directly);
//   - tangdownMemo evaluates fn at most once per execution for the same backing:
//     the key is the function's address plus the %#v rendering of the backing
//     (one registration always renders the same), a hit returns the recorded
//     verdict and evidence, a miss calls fn and records the result. A
//     (bool, any) rule's verdict becomes +1/−1 as tangine itself
//     maps it (deprecated, removed in the next cleanup). A panicking rule
//     records nothing.
func writeMemoHelper(w *strings.Builder) {
	w.WriteString(`const tangdownMemoKey = "tangdown:memo"

func tangdownMemoScope(ctx tangine.Context) func() {
	prev, _ := ctx.Get(tangdownMemoKey)
	ctx.Set(tangdownMemoKey, map[string][2]any{})
	return func() { ctx.Set(tangdownMemoKey, prev) }
}

func tangdownMemo[V float64 | bool](ctx tangine.Context, backing tangine.Backing, fn func(tangine.Context, tangine.Backing) (V, any)) (float64, any) {
	cur, _ := ctx.Get(tangdownMemoKey)
	memo, scoped := cur.(map[string][2]any)
	key := fmt.Sprintf("%p#%#v", fn, backing)
	if r, hit := memo[key]; scoped && hit {
		return r[0].(float64), r[1]
	}
	v, evidence := fn(ctx, backing)
	verdict := -1.0
	switch x := any(v).(type) {
	case float64:
		verdict = x
	case bool:
		if x {
			verdict = 1
		}
	}
	if scoped {
		memo[key] = [2]any{verdict, evidence}
	}
	return verdict, evidence
}

`)
}
