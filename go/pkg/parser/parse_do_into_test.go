//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestParseDoInto — absent clause, one and several ctx outputs, and the old-form/brace/empty/non-ctx errors
package parser

import (
	"reflect"
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestParseDoInto checks that parseDoInto leaves text without "into" untouched,
// reads into {name: ctx["key"], …} (one or two levels, several entries in
// source order), and rejects the removed `into ctx["k"] as name` form, a
// missing '{', an empty block, a non-ctx value, a three-level key, and a
// malformed block.
func TestParseDoInto(t *testing.T) {
	if out, rest, err := parseDoInto(" when `X`", textAt{line: 1}, "t.md"); err != nil || out != nil || rest != " when `X`" {
		t.Errorf("absent = %+v, %q, %v", out, rest, err)
	}
	if out, rest, err := parseDoInto(" into {total: ctx[\"total\"]} when", textAt{line: 1}, "t.md"); err != nil || !reflect.DeepEqual(out, []ast.DoOutput{{Key: "total", Name: "total"}}) || rest != " when" {
		t.Errorf("one = %+v, %q, %v", out, rest, err)
	}
	want := []ast.DoOutput{{Key: "mt", Name: "token"}, {Key: "user", Sub: "token-hash", Name: "hash"}}
	if out, _, err := parseDoInto(" into {token: ctx[\"mt\"], hash: ctx[\"user\"][\"token-hash\"]}", textAt{line: 1}, "t.md"); err != nil || !reflect.DeepEqual(out, want) {
		t.Errorf("two = %+v, %v", out, err)
	}
	errs := []struct{ in, msg string }{
		{` into {v: ctx["judgments"]}`, "read-only"},
		{` into {v: judgments["ready"]}`, "read-only"},
		{" into ctx[\"total\"] as total", "is no longer accepted"},
		{" into \"total\"", "expected '{' after 'into'"},
		{" into {}", "empty output block"},
		{" into {total: \"total\"}", "must be written to a ctx reference"},
		{" into {total: {a: ctx[\"x\"]}}", "must be written to a ctx reference"},
		{" into {total: ctx[\"a\"][\"b\"][\"c\"]}", "deeper than two levels"},
		{" into {total: ctx[\"a\"]", "expected ',' or '}'"},
	}
	for _, c := range errs {
		if _, _, err := parseDoInto(c.in, textAt{line: 1}, "t.md"); err == nil || !strings.Contains(err.Error(), c.msg) {
			t.Errorf("%q: err = %v, want %q", c.in, err, c.msg)
		}
	}
}
