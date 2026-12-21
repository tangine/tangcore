//ff:func feature=tangdown type=engine control=sequence
//ff:what TestCompileDocumentRuleErrors — rules without a host function and unresolvable host predicates are compile errors
package eval

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestCompileDocumentRuleErrors(t *testing.T) {
	bare := &ast.Document{Path: "c.md", Rules: []ast.InlineRule{{Name: "a", Line: 1}}}
	if fns, err := CompileDocument(bare, CompileOptions{}); err == nil || fns != nil || !strings.Contains(err.Error(), "no host function") {
		t.Fatalf("no host function: fns=%v err=%v", fns, err)
	}
	unresolved := &ast.Document{Rules: []ast.InlineRule{{Name: "h", Using: &ast.Ref{Alias: "nlp", Name: "spam"}}}}
	if fns, err := CompileDocument(unresolved, CompileOptions{Resolver: fakeResolver{}}); err == nil || fns != nil || !strings.Contains(err.Error(), "unresolved host predicate") {
		t.Fatalf("unresolved: fns=%v err=%v", fns, err)
	}
}
