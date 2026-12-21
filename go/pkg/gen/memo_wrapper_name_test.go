//ff:func feature=tangdown type=codegen control=sequence
//ff:what TestMemoWrapperName — aliased and same-package using functions get a tangdownRule-prefixed exported name

//go:build ignore

package gen

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestMemoWrapperName(t *testing.T) {
	if got := memoWrapperName(&ast.Ref{Alias: "auth", Name: "verifyPassword"}); got != "tangdownRuleAuthVerifyPassword" {
		t.Errorf("aliased = %q", got)
	}
	if got := memoWrapperName(&ast.Ref{Name: "isAdult"}); got != "tangdownRuleIsAdult" {
		t.Errorf("local = %q", got)
	}
}
