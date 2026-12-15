//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestParseDoExecKo — do statement success paths (unconditional, 한다/쓴다, 한 번만/한번만, 확신, 아니면, arguments, output, particle spacing) and malformed bodies
package ko

import (
	"reflect"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestParseDoExecKo drives parseDoExecKo (verb already stripped) over the do
// statement forms — with and without 한 번만 (spaced or attached), a 확신 gate,
// a named argument block (nested objects/arrays, empty nested {} / []) closed by
// attached/spaced 로/으로, and an output block (one or more entries) with
// attached/spaced 해서/에 — and over every malformed body, including the
// retired positional, quoted-key and '해서 맥락["k"] 에 이름 을' output forms.
func TestParseDoExecKo(t *testing.T) {
	sum := &ast.Ref{Alias: "math", Name: "Sum"}
	gate := &ast.Certainty{Op: "at least", Percent: 75}
	args := []ast.DoArg{{Name: "list", Kind: ast.CtxArg, Value: "list"}, {Name: "key", Kind: ast.StringArg, Value: "money"}}
	total := []ast.DoOutput{{Key: "total", Name: "total"}}
	nested := []ast.DoArg{{Name: "claims", Kind: ast.ObjectArg, Items: []ast.DoArg{{Name: "id", Kind: ast.CtxArg, Value: "user", Sub: "id"}, {Name: "roles", Kind: ast.ArrayArg, Items: []ast.DoArg{{Kind: ast.StringArg, Value: "admin"}, {Kind: ast.ObjectArg, Items: []ast.DoArg{{Name: "a", Kind: ast.NumberArg, Value: "1"}}}}}, {Name: "empty", Kind: ast.ObjectArg}, {Name: "none", Kind: ast.ArrayArg}}}}
	two := []ast.DoOutput{{Key: "mt", Name: "token"}, {Key: "mt-hash", Name: "hash"}}
	ok := []struct {
		body  string
		write bool
		want  ast.Exec
	}{
		{"`X` 면 `F`", false, ast.Exec{Func: &ast.Ref{Name: "F"}}},
		{"`X` 면 `F` 을", false, ast.Exec{Func: &ast.Ref{Name: "F"}}},
		{"`X` 확신 75% 이상이면 한 번만 `F`", false, ast.Exec{Func: &ast.Ref{Name: "F"}, Once: true, Certainty: gate}},
		{"`X` 면 한번만 `F`", false, ast.Exec{Func: &ast.Ref{Name: "F"}, Once: true}},
		{"`X` 면 {list: 맥락[\"list\"], key: \"money\"} 로 `math`.`Sum`", false, ast.Exec{Func: sum, Args: args}},
		{"`X` 면 한 번만 {list: 맥락[\"list\"], key: \"money\"} 로 `math`.`Sum` 해서 {total: 맥락[\"total\"]} 에 ", true, ast.Exec{Func: sum, Once: true, Args: args, Outputs: total}},
		{"`X` 면 {list:맥락[\"list\"],key:\"money\"}로`math`.`Sum`해서{total:맥락[\"total\"]}에", true, ast.Exec{Func: sum, Args: args, Outputs: total}},
		{"`X` 이 아니면 `F`", false, ast.Exec{Func: &ast.Ref{Name: "F"}, Unless: true}},
		{"`X` 가 아니면 {code: 403, message: \"exam_close\"} 로 `error`.`response`", false, ast.Exec{Func: &ast.Ref{Alias: "error", Name: "response"}, Unless: true, Args: []ast.DoArg{{Name: "code", Kind: ast.NumberArg, Value: "403"}, {Name: "message", Kind: ast.StringArg, Value: "exam_close"}}}},
		{"`X` 면 `math`.`Sum` 해서 {total: 맥락[\"total\"]} 에 ", true, ast.Exec{Func: sum, Outputs: total}},
		{"`X` 면 {claims: {id: 맥락[\"user\"][\"id\"], roles: [\"admin\", {a: 1}], empty: {}, none: []}} 로 `math`.`Sum` 해서 {token: 맥락[\"mt\"], hash: 맥락[\"mt-hash\"]} 에 ", true, ast.Exec{Func: sum, Args: nested, Outputs: two}},
	}
	uncond := []struct {
		body  string
		write bool
		want  ast.Exec
	}{
		{"`F` ", false, ast.Exec{Func: &ast.Ref{Name: "F"}}},
		{"`math`.`Sum` ", false, ast.Exec{Func: sum}},
		{"한 번만 `F` ", false, ast.Exec{Func: &ast.Ref{Name: "F"}, Once: true}},
		{"{id: 맥락[\"me\"][\"sid\"]} 로 `Session`.`FindByID` 해서 {sess: 맥락[\"sess\"]} 에 ", true, ast.Exec{Func: &ast.Ref{Alias: "Session", Name: "FindByID"}, Args: []ast.DoArg{{Name: "id", Kind: ast.CtxArg, Value: "me", Sub: "sid"}}, Outputs: []ast.DoOutput{{Key: "sess", Name: "sess"}}}},
		{"`F` 해서 {token: 맥락[\"mt\"], hash: 맥락[\"mt-hash\"]} 에 ", true, ast.Exec{Func: &ast.Ref{Name: "F"}, Outputs: two}},
		{"`F`해서{token:맥락[\"mt\"],hash:맥락[\"mt-hash\"]}에", true, ast.Exec{Func: &ast.Ref{Name: "F"}, Outputs: two}},
	}
	for _, c := range uncond {
		got, err := parseDoExecKo(c.body, c.write, 4, "t.md")
		zeroPosKo(&got)
		if err != nil {
			t.Errorf("%q: %v", c.body, err)
			continue
		}
		c.want.Kind, c.want.Line = ast.DoExec, 4
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q = %+v, want %+v", c.body, got, c.want)
		}
	}
	for _, c := range ok {
		got, err := parseDoExecKo(c.body, c.write, 4, "t.md")
		zeroPosKo(&got)
		if err != nil {
			t.Errorf("%q: %v", c.body, err)
			continue
		}
		c.want.Kind, c.want.Node, c.want.Line = ast.DoExec, "X", 4
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q = %+v, want %+v", c.body, got, c.want)
		}
	}
	bad := []struct {
		body  string
		write bool
	}{
		{"면 `F`", false},                           // missing node
		{"`X` 면", false},                           // missing function ref
		{"`X` 면 그리고 `F`", false},                   // stray condition text
		{"`X` 확신 150% 이상이면 `F`", false},            // bad gate
		{"`X` 면 {a: 1} `F`", false},                // arguments without 로
		{"`X` 면 {a: tru} 로 `F`", false},            // malformed literal
		{"`X` 면 한 번만", false},                      // once without ref
		{"`X` 면 {a: 1} 로", false},                  // arguments without ref
		{"`X` 면 `F` `Z`", false},                   // trailing text
		{"`X` 면 `F` 해서 {k: 맥락[\"k\"]} 에", false},   // output with 한다
		{"`X` 면 `F` 해서 맥락[\"k\"] 에 k 을", true},     // retired output form
		{"`F` 해서 맥락[\"k\"] 에 k 을", true},           // retired output form, unconditional
		{"`X` 면 {} 로 `F`", false},                  // empty top-level argument block
		{"`X` 면 {a: {b: 1} 로 `F`", false},          // unclosed nested object
		{"`X` 면 `F` 에", true},                      // 쓴다 without 해서
		{"`X` 면 \"list\", \"money\" 로 `F`", false}, // retired positional inputs
		{"`X` 면 `F` 해서 \"k\" 에", true},             // retired quoted output
		{"`X` 면 `F` 해서 {k: ctx[\"k\"]} 에", true},   // EN ctx spelling
		{"`X` 면 `F` 한 번만", false},                  // once after the ref
		{"`X` 이 아니면", false},                       // negated condition without a function ref
		{"`X` 확신 75% 이상이면", false},                 // gated condition without a function ref
	}
	for _, c := range bad {
		if _, err := parseDoExecKo(c.body, c.write, 1, "t.md"); err == nil {
			t.Errorf("%q (write=%v): expected error", c.body, c.write)
		}
	}
}
