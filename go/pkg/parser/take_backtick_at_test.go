//ff:func feature=tango type=parser control=sequence
//ff:what TestTakeBacktickAt — a backtick name is placed at its span; text without one gives ok=false
package parser

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestTakeBacktickAt covers both branches of takeBacktickAt.
func TestTakeBacktickAt(t *testing.T) {
	s := " `ab` x"
	name, rest, span, ok := takeBacktickAt(s, textAt{line: 1, col: 1, n: len(s)})
	if !ok || name != "ab" || rest != " x" || span != (ast.Span{Line: 1, Col: 2, EndLine: 1, EndCol: 6}) {
		t.Errorf("takeBacktickAt = %q, %q, %+v, %v", name, rest, span, ok)
	}
	if name, _, span, ok := takeBacktickAt("ab", textAt{line: 1, col: 1, n: 2}); ok || name != "" || span != (ast.Span{}) {
		t.Errorf("no name = %q, %+v, %v", name, span, ok)
	}
}
