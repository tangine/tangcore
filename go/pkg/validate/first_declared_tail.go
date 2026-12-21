//ff:func feature=tangdown type=util control=selection
//ff:what firstDeclaredTail — the " (first declared at line N)" suffix of a duplicate diagnostic, or "" when N is unknown
package validate

import "fmt"

// firstDeclaredTail returns " (first declared at line N)" for a known line,
// and "" for line 0 (a .geul-loaded AST carries no source lines), where the
// tail would only say "line 0".
func firstDeclaredTail(line int) string {
	switch {
	case line > 0:
		return fmt.Sprintf(" (first declared at line %d)", line)
	default:
		return ""
	}
}
