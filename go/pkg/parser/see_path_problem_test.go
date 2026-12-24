//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestSeePathProblem — a Go import path See gives TGP-026 naming the logical path; logical and relative paths pass
package parser

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/diag"
)

func TestSeePathProblem(t *testing.T) {
	bad := []struct{ path, want string }{
		{"github.com/tangine/tangstd/go/pkg/errors", `write the logical path "tangstd/errors"`},
		{"github.com/tangine/tangcore/go/pkg/log", `write the logical path "tangdown/log"`},
		{"example.com/app/internal/pay", "relative to the project root, without the module path"},
	}
	for _, c := range bad {
		it := item{Text: "see `x` from `" + c.path + "`", Line: 7}
		_, err := parseSeeItem(it, "t.md")
		if err == nil {
			t.Fatalf("%s: expected TGP-026", c.path)
		}
		le, ok := err.(*lineError)
		if !ok || le.Code != diag.CodeSeePath || le.Line != 7 || !strings.Contains(le.Msg, c.want) {
			t.Errorf("%s: got %v", c.path, err)
		}
	}
	for _, p := range []string{"tangstd/errors", "tangdown/log", "internal/pay", "admin", "./admin", "../admin", "..", "yongol/model"} {
		if msg, isBad := seePathProblem(p); isBad {
			t.Errorf("%s: unexpected problem %q", p, msg)
		}
	}
}
