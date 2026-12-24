//ff:func feature=tangdown type=validator control=sequence
//ff:what TestUsageNameErrs — known and unknown argument names, no outputs, known and unknown output names, in: wildcard skips argument names only
package gen

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
)

func TestUsageNameErrs(t *testing.T) {
	e := funcsEntry{In: []string{"a", "b"}, Out: []string{"id"}, UsageKnown: true}
	site := funcSite{Ref: &ast.Ref{Alias: "p", Name: "F"}, Args: []ast.DoArg{{Name: "a"}, {Name: "z"}}, Outputs: []ast.DoOutput{{Key: "r", Name: "id"}, {Key: "s", Name: "nope"}}}
	errs := usageNameErrs("d.md", "W", site, e)
	want := []string{
		`d.md:0: W: argument "z" is not an in: name in the Usage of "F" (allowed: a, b)`,
		`d.md:0: W: output "nope" is not an out: name in the Usage of "F" (allowed: id)`,
	}
	if len(errs) != 2 || errs[:1].Error() != want[0] || errs[1:2].Error() != want[1] || errs[0].Code != diag.CodeFuncInName || errs[1].Code != diag.CodeFuncOutName {
		t.Errorf("got %v, want %v", errs, want)
	}
	site = funcSite{Ref: site.Ref, Args: []ast.DoArg{{Name: "b"}}, Outputs: []ast.DoOutput{{Key: "r", Name: "id"}}}
	if errs := usageNameErrs("d.md", "W", site, e); errs != nil {
		t.Errorf("matching names: got %v", errs)
	}
	site.Outputs = nil
	if errs := usageNameErrs("d.md", "W", site, funcsEntry{In: []string{"b"}}); errs != nil {
		t.Errorf("no output: got %v", errs)
	}
	site = funcSite{Ref: site.Ref, Args: []ast.DoArg{{Name: "user"}, {Name: "access_token"}}, Outputs: []ast.DoOutput{{Key: "r", Name: "nope"}}}
	errs = usageNameErrs("d.md", "W", site, funcsEntry{In: []string{"*"}, Out: []string{"id"}})
	if len(errs) != 1 || errs[:1].Error() != `d.md:0: W: output "nope" is not an out: name in the Usage of "F" (allowed: id)` {
		t.Errorf("wildcard in: got %v", errs)
	}
}
