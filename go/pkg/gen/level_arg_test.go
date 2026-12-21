//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what TestLevelArg — tests levelArg mapping for fail, review, and unset
package gen

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestLevelArg(t *testing.T) {
	cases := []struct {
		in   ast.Level
		want string
	}{
		{ast.LevelFail, "tangine.Fail"},
		{ast.LevelReview, "tangine.Review"},
		{ast.LevelUnset, ""},
	}
	for _, c := range cases {
		if got := levelArg(c.in); got != c.want {
			t.Errorf("levelArg(%v) = %q, want %q", c.in, got, c.want)
		}
	}
}
