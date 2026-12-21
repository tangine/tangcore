//ff:func feature=tangdown type=util control=sequence
//ff:what funcsTree — test fixture: a module whose TANGDOWN package pol calls a function of a Go package that lists no Funcs
package translatego

// funcsTree returns, as writeTree takes them, module fx with the Go package
// fx/calls (no Funcs registry) and the TANGDOWN package pol whose rule `ok`
// uses `c`.`Gate` through See `c` from `calls`: the package check accepts
// it, gen.CheckFuncs reports that fx/calls has no Funcs.
func funcsTree() map[string]string {
	return map[string]string{
		"go.mod":         "module fx\n\ngo 1.25\n",
		"calls/calls.go": "package calls\n\nfunc Gate() {}\n",
		"pol/p.md": "# Policy\n\n" +
			"## tangdown:Subject\n- this document is `p` of `pol`\n\n" +
			"## tangdown:See\n- see `c` from `calls`\n\n" +
			"## tangdown:Rules\n- `ok` uses `c`.`Gate`\n\n" +
			"## tangdown:Cases\n" +
			"- in case of `n`\n" +
			"  1. `ok` is a general rule\n",
	}
}
