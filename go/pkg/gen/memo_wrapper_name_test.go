//ff:func feature=tango type=codegen control=sequence
//ff:what TestMemoWrapperName — aliased and same-package using functions get a tangoRule-prefixed exported name

//go:build ignore

package gen

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestMemoWrapperName(t *testing.T) {
	if got := memoWrapperName(&ast.Ref{Alias: "auth", Name: "verifyPassword"}); got != "tangoRuleAuthVerifyPassword" {
		t.Errorf("aliased = %q", got)
	}
	if got := memoWrapperName(&ast.Ref{Name: "isAdult"}); got != "tangoRuleIsAdult" {
		t.Errorf("local = %q", got)
	}
}
