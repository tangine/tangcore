//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what TestArgNameErr — array elements skip the name check; object fields need a name that is new in their object
package validate

import (
	"fmt"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestArgNameErr checks every branch of argNameErr, and that an accepted name
// is recorded so its repetition is reported.
func TestArgNameErr(t *testing.T) {
	s := argSite{Path: "d.md", At: ast.Span{Line: 2}, Owner: `rule "r"`, What: "rule argument"}
	seen := map[string]bool{}
	cases := []struct {
		at, p string
		kind  ast.DoArgKind
		name  string
		want  string
	}{
		{"xs", "xs[0]", ast.ArrayArg, "", "<nil>"},
		{"", "", ast.ObjectArg, "", `d.md:2: rule "r": rule argument has an empty name`},
		{"o", "o.", ast.ObjectArg, "", `d.md:2: rule "r": rule argument "o" has a field with an empty name`},
		{"o", "o.a", ast.ObjectArg, "a", "<nil>"},
		{"o", "o.a", ast.ObjectArg, "a", `d.md:2: rule "r": duplicate rule argument name "o.a"`},
	}
	for _, c := range cases {
		if got := fmt.Sprint(argNameErr(s, c.at, c.p, c.kind, ast.DoArg{Name: c.name}, seen)); got != c.want {
			t.Errorf("argNameErr(%q, %q, %s, %q) = %s, want %s", c.at, c.p, c.kind, c.name, got, c.want)
		}
	}
}
