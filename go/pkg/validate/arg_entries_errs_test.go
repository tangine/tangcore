//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what TestArgEntriesErrs — names, duplicate keys and entry paths of an argument block, nested objects and arrays included
package validate

import (
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestArgEntriesErrs checks argEntriesErrs on whole argument blocks: the
// allowed shapes (object, array of scalars and objects, nested empty {} / [])
// pass; empty names (top-level and nested), duplicate keys (top-level and in a
// nested object) and too-deep nesting are reported with the path of the entry.
func TestArgEntriesErrs(t *testing.T) {
	s := argSite{Path: "d.md", At: ast.Span{Line: 7}, Owner: `provides "p"`, What: "do argument"}
	ctx := func(n, k string) ast.DoArg { return ast.DoArg{Name: n, Kind: ast.CtxArg, Value: k} }
	obj := func(n string, items ...ast.DoArg) ast.DoArg {
		return ast.DoArg{Name: n, Kind: ast.ObjectArg, Items: items}
	}
	arr := func(n string, items ...ast.DoArg) ast.DoArg {
		return ast.DoArg{Name: n, Kind: ast.ArrayArg, Items: items}
	}
	num := ast.DoArg{Kind: ast.NumberArg, Value: "1"}
	cases := []struct {
		name string
		args []ast.DoArg
		want string
	}{
		{"allowed shapes", []ast.DoArg{
			obj("claims", ctx("id", "user"), ctx("email", "user")),
			arr("items", num, obj("", ctx("a", "x")), obj("")),
			obj("empty"), arr("none"),
		}, ""},
		{"empty top name", []ast.DoArg{ctx("", "k")}, `d.md:7: provides "p": do argument has an empty name`},
		{"empty nested name", []ast.DoArg{arr("items", obj("", ctx("", "k")))}, `d.md:7: provides "p": do argument "items[0]" has a field with an empty name`},
		{"duplicate top", []ast.DoArg{ctx("a", "k"), ctx("a", "j")}, `d.md:7: provides "p": duplicate do argument name "a"`},
		{"duplicate nested", []ast.DoArg{obj("claims", ctx("id", "k"), ctx("id", "j"))}, `d.md:7: provides "p": duplicate do argument name "claims.id"`},
		{"same key in sibling objects", []ast.DoArg{arr("items", obj("", ctx("a", "k")), obj("", ctx("a", "j")))}, ""},
		{"object in object", []ast.DoArg{obj("o", obj("p"))}, `d.md:7: provides "p": do argument "o.p" nests an object too deeply`},
		{"array in array", []ast.DoArg{arr("a", arr(""))}, `d.md:7: provides "p": do argument "a[0]" nests an array too deeply`},
		{"array in array object", []ast.DoArg{arr("b", obj("", arr("c")))}, `d.md:7: provides "p": do argument "b[0].c" nests an array too deeply`},
		{"bad value in array object", []ast.DoArg{arr("b", obj("", ctx("c", "")))}, `d.md:7: provides "p": do argument "b[0].c" has an empty ctx key`},
	}
	for _, c := range cases {
		errs := argEntriesErrs(s, "", ast.ObjectArg, 1, c.args)
		if c.want == "" && len(errs) != 0 || c.want != "" && (len(errs) != 1 || !strings.HasPrefix(errs[0].Error(), c.want)) {
			t.Errorf("%s: got %v, want %q", c.name, errs, c.want)
		}
	}
}
