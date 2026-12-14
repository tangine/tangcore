//ff:func feature=tango type=codegen control=sequence
//ff:what writeCtxArgHelper — writes the shared tangoCtxArg function (a nested do-argument ctx read; missing → nil)

//go:build ignore

package gen

import "strings"

// writeCtxArgHelper writes the shared tangoCtxArg function: it reads a 1–2
// step ctx path exactly as toulmin reads an InSpec Path (Backing.Get — a map key
// or struct field for the second step) and returns nil when the path is
// absent. Generated do calls use it for ctx references inside an object/array
// argument value, so they are read when the call's backing are built.
func writeCtxArgHelper(w *strings.Builder) {
	w.WriteString(`func tangoCtxArg(ctx toulmin.Context, path ...string) any {
	v, _ := toulmin.Backing{toulmin.InSpec{Path: path}}.Get(ctx, "")
	return v
}

`)
}
