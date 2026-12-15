//ff:type feature=tango type=model
//ff:what goIdentEntry — one Go identifier gen will emit in a scope, with the tango name it came from
package validate

import "github.com/toulminhq/tangocore/go/pkg/ast"

// goIdentEntry is one Go identifier gen will declare (or reserve) in a single
// Go scope: Ident is the identifier, Owner names its origin for diagnostics
// (`rule "order received"`, `import "fmt"`, `Go keyword "type"`), At is the
// origin's name (or declaration) span (zero for reserved identifiers).
type goIdentEntry struct {
	Ident string
	Owner string
	At    ast.Span
}
