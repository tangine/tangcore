//ff:func feature=tangdown type=codegen control=sequence
//ff:what writeCtxArgHelper — writes the shared tangdownCtxArg function (a nested do-argument ctx read; missing → nil)

//go:build ignore

package gen

import "strings"

// writeCtxArgHelper writes the shared tangdownCtxArg function: it reads a 1–2
// step ctx path exactly as tangine reads an InSpec Path (Backing.Get — a map key
// or struct field for the second step) and returns nil when the path is
// absent. Generated do calls use it for ctx references inside an object/array
// argument value, so they are read when the call's backing are built.
func writeCtxArgHelper(w *strings.Builder) {
	w.WriteString(`func tangdownCtxArg(ctx tangine.Context, path ...string) any {
	v, _ := tangine.Backing{tangine.InSpec{Path: path}}.Get(ctx, "")
	return v
}

`)
}
