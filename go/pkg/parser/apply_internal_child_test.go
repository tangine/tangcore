//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestApplyInternalChild — do statements are appended to Execs; run/check, undo, malformed and unrecognized children are errors
package parser

import (
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestApplyInternalChild(t *testing.T) {
	in := ast.Internal{Line: 7}
	if err := applyInternalChild(&in, item{Text: "do `f` when `a`", Line: 8}, "f.md"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := applyInternalChild(&in, item{Text: "do `g`", Line: 9}, "f.md"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(in.Execs) != 2 || in.Execs[0].Node != "a" || in.Execs[1].Node != "" || in.Execs[1].Line != 9 {
		t.Fatalf("unexpected %+v", in)
	}
	for _, tc := range []struct{ text, want string }{
		{"run `a`", "f.md:10: internal line 7: run/check statements are not accepted in a body"},
		{"check `b`", "f.md:10: internal line 7: run/check statements are not accepted in a body"},
		{"undo `f` when `a`", "f.md:10: internal line 7: undo is not accepted in a body"},
		{"do `f` when a", "f.md:10: expected backtick-quoted case"},
		{"bogus", "f.md:10: internal line 7: unrecognized statement: \"bogus\""},
	} {
		err := applyInternalChild(&in, item{Text: tc.text, Line: 10}, "f.md")
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%q: expected %q, got %v", tc.text, tc.want, err)
		}
	}
	if len(in.Execs) != 2 || len(in.Runs) != 0 || len(in.Checks) != 0 {
		t.Fatalf("rejected children must not be appended: %+v", in)
	}
}
