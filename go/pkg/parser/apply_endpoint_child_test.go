//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestApplyEndpointChild — required and do (conditional or not) are appended; run/check, undo, malformed and unrecognized children are errors
package parser

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestApplyEndpointChild(t *testing.T) {
	ep := ast.Endpoint{Name: "p"}
	for _, text := range []string{"`n` is required", "do `f` when `a`", "do `g` unless `a`", "do `h`"} {
		if err := applyEndpointChild(&ep, item{Text: text, Line: 2}, "f.md"); err != nil {
			t.Fatalf("%q: unexpected error: %v", text, err)
		}
	}
	if len(ep.Requires) != 1 || len(ep.Execs) != 3 || !ep.Execs[1].Unless || ep.Execs[2].Node != "" {
		t.Fatalf("unexpected %+v", ep)
	}
	for _, text := range []string{"run `a`", "check `b`", "run a"} {
		err := applyEndpointChild(&ep, item{Text: text, Line: 3}, "f.md")
		if err == nil || !strings.Contains(err.Error(), `f.md:3: provides "p": run/check statements are not accepted in a body`) {
			t.Errorf("%q: expected the run/check rejection, got %v", text, err)
		}
	}
	for _, text := range []string{"`n` is required x", "do `f` sometime `a`", "undo `f` when `a`", "bogus"} {
		if err := applyEndpointChild(&ep, item{Text: text, Line: 4}, "f.md"); err == nil {
			t.Errorf("%q: expected an error", text)
		}
	}
	if len(ep.Runs) != 0 || len(ep.Checks) != 0 || len(ep.Execs) != 3 {
		t.Fatalf("rejected children must not be appended: %+v", ep)
	}
}
