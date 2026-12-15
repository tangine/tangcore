//ff:func feature=tango type=parser control=sequence
//ff:what TestTextAtSpan — a located text gives the span between two suffixes; an unlocated one gives none
package parser

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestTextAtSpan covers both branches of textAt.span.
func TestTextAtSpan(t *testing.T) {
	at := textAt{line: 2, col: 5, n: 10}
	if got := at.span("cdefghij", "ghij"); got != (ast.Span{Line: 2, Col: 7, EndLine: 2, EndCol: 11}) {
		t.Errorf("located = %+v", got)
	}
	if got := (textAt{line: 2, n: 10}).span("x", ""); got != (ast.Span{}) {
		t.Errorf("unlocated = %+v", got)
	}
}
