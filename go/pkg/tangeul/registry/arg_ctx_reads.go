//ff:func feature=tango type=util control=iteration dimension=1
//ff:what argCtxReads — the context keys an argument block reads, nested objects and arrays included
package registry

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// argCtxReads returns one ctxRead per context reference in args (a do's
// named arguments or a rule's `{…}` arguments), at any depth: a top-level
// 맥락["k"], 맥락["k"]["s"], and those inside object fields and array
// elements. via names the reader for every read it returns.
func argCtxReads(args []ast.DoArg, via string) []ctxRead {
	var out []ctxRead
	for _, a := range args {
		if a.Kind == ast.CtxArg && a.Value == "judgments" {
			continue
		}
		if a.Kind == ast.CtxArg {
			out = append(out, ctxRead{Key: a.Value, Via: via, At: a.ValueSpan})
			continue
		}
		out = append(out, argCtxReads(a.Items, via)...)
	}
	return out
}
