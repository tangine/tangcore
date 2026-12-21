//ff:func feature=tangdown type=analyzer control=sequence
//ff:what TestStringLiteral — string literal, non-string literal, non-literal and malformed quoting
package gen

import (
	goast "go/ast"
	"go/token"
	"testing"
)

func TestStringLiteral(t *testing.T) {
	if s, ok := stringLiteral(&goast.BasicLit{Kind: token.STRING, Value: "`a`"}); !ok || s != "a" {
		t.Errorf("raw string: got %q %v", s, ok)
	}
	if _, ok := stringLiteral(&goast.BasicLit{Kind: token.INT, Value: "1"}); ok {
		t.Error("int literal: want not ok")
	}
	if _, ok := stringLiteral(goast.NewIdent("x")); ok {
		t.Error("identifier: want not ok")
	}
	if _, ok := stringLiteral(&goast.BasicLit{Kind: token.STRING, Value: `"bad`}); ok {
		t.Error("malformed quoting: want not ok")
	}
}
