//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestParseDoExecBareBlock — a block without 'with' or 'into', after once or after the with clause, is an arg-block error
package parser

import (
	"errors"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// TestParseDoExecBareBlock covers parseDoExec's two bareBlock errors.
func TestParseDoExecBareBlock(t *testing.T) {
	for _, in := range []string{"`f` once {a: 1} when `c`", "`f` with {a: 1} {b: 2} when `c`"} {
		_, matched, err := parseDoExec(in, textAt{line: 1}, "t.md")
		var le *lineError
		if !matched || !errors.As(err, &le) || le.Code != diag.CodeArgBlock {
			t.Errorf("parseDoExec(%q) = %v, %v; want %s", in, matched, err, diag.CodeArgBlock)
		}
	}
}
