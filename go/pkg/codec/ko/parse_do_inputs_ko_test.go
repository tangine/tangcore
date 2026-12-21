//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestParseDoInputsKo — one/several named arguments, attached/spaced 로·으로, rest handoff, and every error path
package ko

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestParseDoInputsKo drives parseDoInputsKo over argument blocks with one or
// several arguments (nested objects/arrays included), closed by 로/으로 attached or spaced, checking the
// arguments (source order kept) and the text handed back for the function ref.
// An empty top-level block, a bad argument, a missing ',' or '}', and a missing or glued
// 로/으로 are errors. Duplicate names pass here (validate rejects them).
func TestParseDoInputsKo(t *testing.T) {
	list := ast.DoArg{Name: "list", Kind: ast.CtxArg, Value: "list"}
	key := ast.DoArg{Name: "key", Kind: ast.StringArg, Value: "money"}
	ok := []struct {
		in   string
		want []ast.DoArg
		rest string
	}{
		{"{list: 맥락[\"list\"], key: \"money\"} 로 `F`", []ast.DoArg{list, key}, " `F`"},
		{" {key:\"money\",list:맥락[\"list\"]}로`F`", []ast.DoArg{key, list}, "`F`"},
		{"{list: 맥락[\"list\"]} 으로", []ast.DoArg{list}, ""},
		{"{key: \"money\", key: \"money\"} 로 `F`", []ast.DoArg{key, key}, " `F`"},
		{"{claims: {id: 맥락[\"u\"], tags: []}} 로 `F`", []ast.DoArg{{Name: "claims", Kind: ast.ObjectArg, Items: []ast.DoArg{{Name: "id", Kind: ast.CtxArg, Value: "u"}, {Name: "tags", Kind: ast.ArrayArg}}}}, " `F`"},
	}
	for _, c := range ok {
		got, rest, err := parseDoInputsKo(c.in, 1, "t.md")
		zeroPosKo(&got)
		if err != nil || !reflect.DeepEqual(got, c.want) || rest != c.rest {
			t.Errorf("%q = %+v, %q, %v", c.in, got, rest, err)
		}
	}
	for _, in := range []string{
		"{} 로 `F`",
		"{list: 맥락[\"list\"] key: \"money\"} 로 `F`",
		"{list: 맥락[\"list\"], } 로 `F`",
		"{list: 맥락[\"list\"]} `F`",
		"{list: 맥락[\"list\"]} 로서 `F`",
		"{list: 맥락[\"list\"]",
	} {
		if _, _, err := parseDoInputsKo(in, 1, "t.md"); err == nil {
			t.Errorf("%q: expected error", in)
		}
	}
}
