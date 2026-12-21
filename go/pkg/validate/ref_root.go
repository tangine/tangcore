//ff:func feature=tangdown type=util control=selection
//ff:what refRoot — the Go identifier a Ref's generated selector starts with (alias, or the bare name)
package validate

import "github.com/tangine/tangcore/go/pkg/ast"

// refRoot returns the identifier gen's refSelector output starts with: the
// package's import name (importName) for `alias`.`Name`, the verbatim name
// for a local ref.
func refRoot(r ast.Ref) string {
	switch r.Alias {
	case "":
		return r.Name
	default:
		return importName(r.Alias)
	}
}
