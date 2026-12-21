//ff:func feature=tangdown type=engine control=sequence
//ff:what CompileDoc — compiles every doc rule with document-local-first resolution
package eval

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// CompileDoc compiles every tangdown:Rules entry of doc into a rule-func closure.
// A bare (alias-less) host function name resolves to a sibling document rule
// first, else to res.Predicate.
func CompileDoc(doc *ast.Document, res Resolver) (map[string]func(tangine.Context, tangine.Backing) (float64, any), error) {
	return CompileDocument(doc, CompileOptions{Resolver: res})
}
