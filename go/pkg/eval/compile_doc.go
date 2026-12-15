//ff:func feature=tango type=engine control=sequence
//ff:what CompileDoc — compiles every doc rule with document-local-first resolution
package eval

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

// CompileDoc compiles every tango:Rules entry of doc into a rule-func closure.
// A bare (alias-less) host function name resolves to a sibling document rule
// first, else to res.Predicate.
func CompileDoc(doc *ast.Document, res Resolver) (map[string]func(toulmin.Context, toulmin.Backing) (float64, any), error) {
	return CompileDocument(doc, CompileOptions{Resolver: res})
}
