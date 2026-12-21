//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what TestCollectUsedAliases — tests collectUsedAliases across all nil/empty/non-empty branch combinations
package gen

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestCollectUsedAliases(t *testing.T) {
	cases := []struct {
		name string
		doc  *ast.Document
		want map[string]bool
	}{
		{"empty", &ast.Document{}, map[string]bool{}},
		{"rules using nil, empty and with alias", &ast.Document{Rules: []ast.InlineRule{
			{Name: "a"}, // Using == nil
			{Name: "b", Using: &ast.Ref{Name: "local"}}, // Using != nil, Alias == ""
			{Name: "c", Using: &ast.Ref{Alias: "ratchet", Name: "f"}},
		}}, map[string]bool{"ratchet": true}},
		{"defs specRef nil, empty and with alias", &ast.Document{Defs: []ast.Definition{
			{Name: "noSpecRef"}, // SpecRef == nil
			{Name: "emptyAlias", SpecRef: &ast.Ref{Name: "x"}}, // SpecRef != nil, Alias == ""
			{Name: "withAlias", SpecRef: &ast.Ref{Alias: "pkg", Name: "x"}},
		}}, map[string]bool{"pkg": true}},
		{"nodes using and checking nil, empty and with alias", &ast.Document{Cases: []ast.Case{{Nodes: []ast.Node{
			{Name: "n1"}, // Using == nil, Checking == nil
			{Name: "n2", Using: &ast.Ref{Name: "localFn"}, Checking: &ast.Ref{Name: "sibling"}}, // Alias == ""
			{Name: "n3", Using: &ast.Ref{Alias: "svc", Name: "check"}},
			{Name: "n4", Checking: &ast.Ref{Alias: "admin", Name: "ok"}},
		}}}}, map[string]bool{"svc": true, "admin": true}},
		{"execs func nil, empty and with alias; alias-qualified condition cases", &ast.Document{
			Provides: []ast.Endpoint{{Execs: []ast.Exec{
				{Kind: ast.DoExec}, // Func == nil
				{Kind: ast.DoExec, Func: &ast.Ref{Name: "localFn"}}, // Func != nil, Alias == ""
				{Kind: ast.DoExec, Func: &ast.Ref{Alias: "bank", Name: "withdraw"}},
				{Kind: ast.DoExec, Func: &ast.Ref{Name: "localFn"}, Node: "ok", NodeAlias: "adm"},
			}}},
			Internals: []ast.Internal{{Execs: []ast.Exec{
				{Kind: ast.DoExec}, // Func == nil
				{Kind: ast.DoExec, Func: &ast.Ref{Name: "localFn"}},
				{Kind: ast.DoExec, Func: &ast.Ref{Alias: "mailer", Name: "send"}},
				{Kind: ast.DoExec, Func: &ast.Ref{Name: "localFn"}, Node: "ok", NodeAlias: "gate"},
			}}},
			Cases: []ast.Case{{Execs: []ast.Exec{
				{Kind: ast.DoExec, Func: &ast.Ref{Alias: "legacy", Name: "f"}}, // case execs are not generated
			}}},
		}, map[string]bool{"bank": true, "mailer": true, "adm": true, "gate": true}},
	}
	for _, c := range cases {
		if got := collectUsedAliases(c.doc); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %+v, want %+v", c.name, got, c.want)
		}
	}
}
