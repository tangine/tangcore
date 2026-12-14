//ff:type feature=cli type=model
//ff:what fxFiles — the throwaway Go module of the Funcs check rows: a toulmin stub, a package calls with Funcs and a package nofuncs without
package tangocli

// fxFiles is the module example.com/fx a Funcs check row (TGV-033…037) lays
// out beside its documents: a toulmin stub, a package calls whose Funcs lists
// the do function Respond (in: code, out: id) and the rule function Allow
// (in: user-id), and a package nofuncs without Funcs.
var fxFiles = map[string]string{
	"go.mod":             "module example.com/fx\n\ngo 1.22\n",
	"toulmin/toulmin.go": "package toulmin\n\ntype Context interface{}\n\ntype Backing map[string]any\n\ntype FuncEntry struct {\n\tFn    any\n\tUsage string\n}\n\ntype Registry map[string]FuncEntry\n",
	"calls/calls.go": "package calls\n\nimport \"example.com/fx/toulmin\"\n\nvar Funcs = toulmin.Registry{\n\t\"Respond\": {Fn: Respond, Usage: \"in:\\n  code: int64\\nout:\\n  id: string\\n\"},\n\t\"Allow\":   {Fn: Allow, Usage: \"in:\\n  user-id: int64\\n\"},\n}\n\n" +
		"func Respond(ctx toulmin.Context, backing toulmin.Backing) error { return nil }\n\nfunc Allow(toulmin.Context, toulmin.Backing) (float64, any) { return 1, nil }\n",
	"nofuncs/nofuncs.go": "package nofuncs\n",
}
