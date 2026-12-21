//ff:func feature=tangdown type=codegen control=sequence
//ff:what renderMemoWrapper — writes one named rule func that evaluates a using function through the memo

//go:build ignore

package gen

import (
	"fmt"
	"strings"
)

// renderMemoWrapper writes the rule func fnName
// func(tangine.Context, tangine.Backing) (float64, any) that case nodes register
// in place of the using function selector: it evaluates the function through
// tangdownMemo, so within one execution the same function with the same backing
// runs once even when several cases register it. It is a named package-level
// func because tangine derives a node's id from the function's identity —
// closures made by one factory would share it.
func renderMemoWrapper(w *strings.Builder, fnName, selector string) {
	fmt.Fprintf(w, "// %s evaluates %s at most once per execution for the same backing.\n", fnName, selector)
	fmt.Fprintf(w, "func %s(ctx tangine.Context, backing tangine.Backing) (float64, any) {\n", fnName)
	fmt.Fprintf(w, "\treturn tangdownMemo(ctx, backing, %s)\n", selector)
	fmt.Fprintln(w, "}")
	fmt.Fprintln(w)
}
