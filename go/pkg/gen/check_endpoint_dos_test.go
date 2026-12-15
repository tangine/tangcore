//ff:func feature=tango type=codegen control=sequence
//ff:what TestCheckEndpointDos — an endpoint without do statements passes; one with do statements is refused, naming the endpoint and first do line
package gen

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestCheckEndpointDos(t *testing.T) {
	if err := checkEndpointDos(ast.Endpoint{Name: "e", Requires: []ast.Require{{Field: "x"}}, Runs: []string{"c"}}); err != nil {
		t.Fatalf("endpoint without do statements rejected: %v", err)
	}
	ep := ast.Endpoint{Name: "pay", Line: 3, Execs: []ast.Exec{
		{Kind: ast.DoExec, Func: &ast.Ref{Alias: "bank", Name: "charge"}, Node: "c", Line: 5},
		{Kind: ast.DoExec, Func: &ast.Ref{Name: "log"}, Node: "c", Unless: true, Line: 6},
	}}
	err := checkEndpointDos(ep)
	want := `gen: provides "pay" line 5: do statements in a provides body are not supported yet (the generated endpoint structure is not decided)`
	if err == nil || err.Error() != want {
		t.Fatalf("err = %v, want %s", err, want)
	}
}
