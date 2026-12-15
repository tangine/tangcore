//ff:func feature=tango type=engine control=sequence
//ff:what TestCompileHostRule — host Rules declarations bind through Resolver and preserve evidence
package eval

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func TestCompileHostRule(t *testing.T) {
	res := fakeResolver{predicates: map[string]func(toulmin.Context, toulmin.Backing) (float64, any){
		"check\x00bad": func(toulmin.Context, toulmin.Backing) (float64, any) { return 1, "host evidence" },
	}}
	fn, err := Compile(ast.InlineRule{Name: "bad", Using: &ast.Ref{Alias: "check", Name: "bad"}}, res)
	if err != nil {
		t.Fatal(err)
	}
	got, evidence := fn(toulmin.NewContext(), nil)
	if got != 1 || evidence != "host evidence" {
		t.Fatalf("got=%v evidence=%v", got, evidence)
	}
}
