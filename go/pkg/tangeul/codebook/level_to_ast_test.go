//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestLevelToAST — every code maps to its surface value; an unknown code fails
package codebook

import (
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestLevelToAST(t *testing.T) {
	for _, v := range []ast.Level{ast.LevelUnset, ast.LevelFail, ast.LevelReview} {
		c, _ := LevelFromAST(v)
		if got, err := LevelToAST(c); err != nil || got != v {
			t.Fatalf("%v: got %v %v", v, got, err)
		}
	}
	if _, err := LevelToAST(tangine.LevelCode(9)); err == nil {
		t.Fatal("unknown code: want error")
	}
}
