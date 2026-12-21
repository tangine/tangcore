//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what judgesCase — reports whether a body has a conditional do statement (so it judges a case)

//go:build ignore

package gen

// judgesCase reports whether any step of a provides/internal body is a do
// statement with a condition case, i.e. whether its do func evaluates a case
// graph (and so its rules) at all.
func judgesCase(steps []bodyStep) bool {
	for _, s := range steps {
		if s.Exec != nil && s.Exec.Node != "" {
			return true
		}
	}
	return false
}
