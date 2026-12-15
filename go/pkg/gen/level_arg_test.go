//ff:func feature=tango type=codegen control=iteration dimension=1
//ff:what TestLevelArg — tests levelArg mapping for fail, review, and unset
package gen

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestLevelArg(t *testing.T) {
	cases := []struct {
		in   ast.Level
		want string
	}{
		{ast.LevelFail, "toulmin.Fail"},
		{ast.LevelReview, "toulmin.Review"},
		{ast.LevelUnset, ""},
	}
	for _, c := range cases {
		if got := levelArg(c.in); got != c.want {
			t.Errorf("levelArg(%v) = %q, want %q", c.in, got, c.want)
		}
	}
}
