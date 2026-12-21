//ff:func feature=tangdown type=parser control=sequence
//ff:what TestParseRefAt — a reference is placed at its span; a non-reference gives ok=false
package parser

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestParseRefAt covers both branches of parseRefAt.
func TestParseRefAt(t *testing.T) {
	s := " `a`.`b` x"
	ref, rest, ok := parseRefAt(s, textAt{line: 3, col: 5, n: len(s)})
	if !ok || ref.Alias != "a" || ref.Name != "b" || rest != " x" || ref.Span != (ast.Span{Line: 3, Col: 6, EndLine: 3, EndCol: 13}) {
		t.Errorf("parseRefAt = %+v, %q, %v", ref, rest, ok)
	}
	if ref, _, ok := parseRefAt("x", textAt{line: 1, col: 1, n: 1}); ok || ref.Span != (ast.Span{}) {
		t.Errorf("non-reference = %+v, %v", ref, ok)
	}
}
