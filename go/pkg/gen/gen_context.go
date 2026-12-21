//ff:type feature=tangdown type=codegen
//ff:what genContext — shared state threaded through one Generate call
package gen

import "github.com/tangine/tangcore/go/pkg/ast"

// genContext carries the state a single Generate call threads through its
// render functions: the source Document, the resolved Definitions index
// (name -> defInfo), the feature flags that gate optional imports and
// shared helpers, and the dedup'd "checking" wrapper function names keyed
// by target case name, and the Go import paths of the See aliases naming
// TANGDOWN packages (GenerateOptions.Imports).
type genContext struct {
	Doc           *ast.Document
	Defs          map[string]defInfo
	Rules         map[string]ast.InlineRule
	Flags         genFlags
	CheckWrappers map[string]string
	Imports       map[string]string
}
