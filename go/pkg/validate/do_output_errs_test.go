//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what TestDoOutputErrs — empty output names/keys, a repeated output name and a repeated ctx path are rejected
package validate

import (
	"fmt"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestDoOutputErrs checks doOutputErrs: distinct names written to distinct ctx
// paths (a key and the same key with a second level differ) pass; each
// violation yields one error with the owner prefix.
func TestDoOutputErrs(t *testing.T) {
	cases := []struct {
		name string
		outs []ast.DoOutput
		want string
	}{
		{"clean", []ast.DoOutput{{Key: "mt", Name: "token"}, {Key: "mt", Sub: "hash", Name: "hash"}}, ""},
		{"empty name", []ast.DoOutput{{Key: "k"}}, `d.md:4: provides "p": do output has an empty name`},
		{"empty key", []ast.DoOutput{{Name: "o"}}, `d.md:4: provides "p": do output "o" has an empty ctx key`},
		{"same name", []ast.DoOutput{{Key: "a", Name: "o"}, {Key: "b", Name: "o"}}, `d.md:4: provides "p": duplicate do output name "o"`},
		{"same path", []ast.DoOutput{{Key: "a", Sub: "b", Name: "o"}, {Key: "a", Sub: "b", Name: "q"}}, `d.md:4: provides "p": do outputs write ctx["a"]["b"] twice`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			errs := doOutputErrs("d.md", `provides "p"`, ast.Span{Line: 4}, c.outs)
			if c.want == "" && len(errs) != 0 || c.want != "" && (len(errs) != 1 || errs[0].Error() != c.want) {
				t.Fatalf("got %s, want %q", fmt.Sprint(errs), c.want)
			}
		})
	}
}
