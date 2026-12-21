//ff:func feature=tangdown type=codegen control=selection
//ff:what stubKind — classify a host symbol use in generated code (rule ref, do, holds, result, spec constructor)
package gen

import "strings"

// stubKind classifies one alias.Symbol use from its call arguments (args, ""
// when not called) and the generated line it sits on: a bare reference is a
// rule function, a (ctx, nil) call is a do action, a (ctx, specs) call is
// a host predicate (`b, ev :=`) or a host value (`lv, lerr :=`), and any other
// call is a Spec constructor.
func stubKind(line, args string) string {
	switch {
	case args == "":
		return "rule"
	case args == "(ctx, nil)":
		return "do"
	case args == "(ctx, specs)" && strings.Contains(line, "b, ev :="):
		return "holds"
	case args == "(ctx, specs)":
		return "result"
	default:
		return "spec"
	}
}
