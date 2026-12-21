//ff:func feature=tangdown type=engine control=sequence
//ff:what TestCompileHostRule — host Rules declarations bind through Resolver and preserve evidence
package eval

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestCompileHostRule(t *testing.T) {
	res := fakeResolver{predicates: map[string]func(tangine.Context, tangine.Backing) (float64, any){
		"check\x00bad": func(tangine.Context, tangine.Backing) (float64, any) { return 1, "host evidence" },
	}}
	fn, err := Compile(ast.InlineRule{Name: "bad", Using: &ast.Ref{Alias: "check", Name: "bad"}}, res)
	if err != nil {
		t.Fatal(err)
	}
	got, evidence := fn(tangine.NewContext(), nil)
	if got != 1 || evidence != "host evidence" {
		t.Fatalf("got=%v evidence=%v", got, evidence)
	}
}
