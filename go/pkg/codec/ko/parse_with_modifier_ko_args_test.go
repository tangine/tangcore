//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestParseWithModifierKoArgs — {…} rule argument blocks in a 기준절: any position, attached particles, and committed errors
package ko

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestParseWithModifierKoArgs checks that parseWithModifierKo reads one {…} rule
// argument block alone, after, before or between 그리고-joined terms (with 을/를
// spaced or attached to '}'), returning the terms and the block's arguments,
// and that a malformed block, an empty block, a second block, and a block not
// followed by 그리고/기준으로 하는 are errors rather than a backtrack.
func TestParseWithModifierKoArgs(t *testing.T) {
	pw := []ast.DoArg{{Name: "password-hash", Kind: ast.CtxArg, Value: "user", Sub: "password-hash"}, {Name: "n", Kind: ast.NumberArg, Value: "3"}}
	block := "{password-hash: 맥락[\"user\"][\"password-hash\"], n: 3}"
	cases := []struct {
		in    string
		terms []string
	}{
		{block + " 을 기준으로 하는 `auth`.`F` 쓰는", nil},
		{block + "을 기준으로 하는 `auth`.`F` 쓰는", nil},
		{"`차단 목록` 그리고 " + block + " 을 기준으로 하는 `auth`.`F` 쓰는", []string{"차단 목록"}},
		{block + " 그리고 `차단 목록` 을 기준으로 하는 `auth`.`F` 쓰는", []string{"차단 목록"}},
		{"`a` 그리고 " + block + "를 그리고 `b` 를 기준으로 하는 `auth`.`F` 쓰는", []string{"a", "b"}},
	}
	for _, c := range cases {
		terms, args, rest, ok, err := parseWithModifierKo(c.in, 1, "t.md")
		zeroPosKo(&args)
		if err != nil || !ok || !reflect.DeepEqual(terms, c.terms) || !reflect.DeepEqual(args, pw) || rest != " `auth`.`F` 쓰는" {
			t.Errorf("%q = %v, %v, %q, %v, %v", c.in, terms, args, rest, ok, err)
		}
	}
	for _, in := range []string{
		"{a: } 을 기준으로 하는 `F` 쓰는",
		"{} 을 기준으로 하는 `F` 쓰는",
		"{a: 1} 그리고 {b: 2} 을 기준으로 하는 `F` 쓰는",
		"{a: 1} `F` 쓰는",
		"`t` 그리고 {a: 1} 그리고 `F`.`G` 쓰는",
	} {
		if _, _, _, ok, err := parseWithModifierKo(in, 1, "t.md"); ok || err == nil {
			t.Errorf("%q: expected error, got ok=%v err=%v", in, ok, err)
		}
	}
}
