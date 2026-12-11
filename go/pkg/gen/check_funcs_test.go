//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what TestCheckFuncs — every call-site check (rules, case nodes, do statements) against the fixture module's Funcs registries, in document order
package gen

import (
	"strings"
	"testing"

	"github.com/toulminhq/tango/go/pkg/ast"
)

// TestCheckFuncs runs CheckFuncs over a hand-built document whose aliases
// resolve into the fixture module testdata/funcsmod: calls (readable Funcs),
// toulmin (no Funcs), broken (does not parse), dynamic (Funcs not a literal)
// and missing (not in the module) — the last three are one TGV-040 each, at
// their See, before the call-site errors; their calls are not checked.
func TestCheckFuncs(t *testing.T) {
	const p = "testdata/funcsmod/policy.md"
	doc := &ast.Document{
		Path: p,
		Sees: []ast.See{
			{Alias: "c", Package: "example.com/funcsmod/calls"},
			{Alias: "t", Package: "example.com/funcsmod/toulmin"},
			{Alias: "b", Package: "example.com/funcsmod/broken", Line: 30},
			{Alias: "d", Package: "example.com/funcsmod/dynamic", Line: 31},
			{Alias: "d", Package: "example.com/funcsmod/calls", Line: 32},
			{Alias: "m", Package: "example.com/funcsmod/missing", Line: 33, PackageSpan: ast.Span{Line: 33, Col: 9, EndLine: 33, EndCol: 20}},
		},
		Rules: []ast.InlineRule{
			{Name: "rule do", Using: &ast.Ref{Alias: "c", Name: "Respond"}, Line: 20},
			{Name: "rule args", Using: &ast.Ref{Alias: "c", Name: "Allow"}, Args: []ast.DoArg{{Name: "user-id"}, {Name: "who"}}, Line: 21},
		},
		Cases: []ast.Case{{Name: "ok", Nodes: []ast.Node{
			{Name: "allowed", Using: &ast.Ref{Alias: "c", Name: "Allow"}, Line: 1},
			{Name: "gated", Using: &ast.Ref{Alias: "c", Name: "Gate"}, Line: 2},
			{Name: "responds", Using: &ast.Ref{Alias: "c", Name: "Respond"}, Line: 3},
			{Name: "bad", Using: &ast.Ref{Alias: "c", Name: "Bad"}, Line: 4},
			{Name: "nope", Using: &ast.Ref{Alias: "c", Name: "Nope"}, Line: 5},
			{Name: "checked", Using: &ast.Ref{Alias: "c", Name: "Nope"}, Checking: &ast.Ref{Name: "x"}, Line: 6},
			{Name: "local", Using: &ast.Ref{Name: "Nope"}, Line: 7},
			{Name: "plain", Line: 8},
			{Name: "broken", Using: &ast.Ref{Alias: "b", Name: "F"}, Line: 9},
			{Name: "echo", Using: &ast.Ref{Alias: "c", Name: "Echo"}, Line: 23},
		}}},
		Provides: []ast.Endpoint{{Name: "e", Execs: []ast.Exec{
			{Kind: ast.DoExec, Func: &ast.Ref{Alias: "c", Name: "Respond"}, Line: 10,
				Args:    []ast.DoArg{{Name: "code"}, {Name: "bogus"}, {Name: "message"}},
				Outputs: []ast.DoOutput{{Key: "r", Name: "id"}}},
			{Kind: ast.DoExec, Func: &ast.Ref{Alias: "c", Name: "Respond"}, Line: 11, Outputs: []ast.DoOutput{{Key: "r", Name: "id"}, {Key: "s", Name: "nope"}}},
			{Kind: ast.DoExec, Func: &ast.Ref{Alias: "c", Name: "Allow"}, Line: 12, Args: []ast.DoArg{{Name: "user-id"}}, Outputs: []ast.DoOutput{{Key: "r", Name: "x"}}},
			{Kind: ast.DoExec, Func: &ast.Ref{Alias: "c", Name: "Loose"}, Line: 13, Args: []ast.DoArg{{Name: "anything"}}},
			{Kind: ast.DoExec, Func: &ast.Ref{Alias: "c", Name: "Echo"}, Line: 22, Args: []ast.DoArg{{Name: "user"}, {Name: "access_token"}}, Outputs: []ast.DoOutput{{Key: "r", Name: "id"}, {Key: "s", Name: "nope"}}},
			{Kind: ast.DoExec, Func: &ast.Ref{Alias: "t", Name: "X"}, Line: 14},
			{Kind: ast.DoExec, Func: &ast.Ref{Alias: "d", Name: "X"}, Line: 15},
			{Kind: ast.DoExec, Func: &ast.Ref{Name: "local"}, Line: 16},
			{Kind: ast.DoExec, Line: 17},
		}}},
		Internals: []ast.Internal{{Kind: ast.OnEvent, Execs: []ast.Exec{
			{Kind: ast.DoExec, Func: &ast.Ref{Alias: "m", Name: "X"}, Line: 18},
			{Kind: ast.DoExec, Func: &ast.Ref{Alias: "c", Name: "Gate"}, Line: 19, Args: []ast.DoArg{{Name: "a"}}},
		}}},
	}
	err := CheckFuncs(doc)
	if err == nil {
		t.Fatal("expected errors, got nil")
	}
	want := []string{
		p + ":30: see `b`: the Go package \"example.com/funcsmod/broken\" does not parse: ",
		p + ":31: see `d`: Funcs of Go package \"example.com/funcsmod/dynamic\" cannot be read statically: it must be a map literal (toulmin.Registry{…}) whose keys are string literals; the calls through it cannot be checked against Funcs",
		p + ":33: see `m`: cannot locate Go package \"example.com/funcsmod/missing\": ",
		p + ":20: rule `c`.`Respond`: \"Respond\" in Funcs of package \"example.com/funcsmod/calls\" is a do function; a tango:Rules entry needs a rule function",
		p + ":21: rule `c`.`Allow`: argument \"who\" is not an in: name in the Usage of \"Allow\" (allowed: user-id)",
		p + ":3: rule `c`.`Respond`: \"Respond\" in Funcs of package \"example.com/funcsmod/calls\" is a do function; a case node needs a rule function",
		p + ":4: rule `c`.`Bad`: \"Bad\" in Funcs of package \"example.com/funcsmod/calls\" is neither a rule nor a do function (its signature matches neither form); a case node needs a rule function",
		p + ":5: rule `c`.`Nope`: \"Nope\" is not listed in Funcs of package \"example.com/funcsmod/calls\" (listed: Allow, Bad, Echo, Gate, Loose, Respond)",
		p + ":23: rule `c`.`Echo`: \"Echo\" in Funcs of package \"example.com/funcsmod/calls\" is a do function; a case node needs a rule function",
		p + ":10: do `c`.`Respond`: argument \"bogus\" is not an in: name in the Usage of \"Respond\" (allowed: code, message)",
		p + ":11: do `c`.`Respond`: output \"nope\" is not an out: name in the Usage of \"Respond\" (allowed: id)",
		p + ":12: do `c`.`Allow`: \"Allow\" in Funcs of package \"example.com/funcsmod/calls\" is a rule function; a do statement needs a do function",
		p + ":12: do `c`.`Allow`: output \"x\" is not an out: name in the Usage of \"Allow\" (allowed: none)",
		p + ":22: do `c`.`Echo`: output \"nope\" is not an out: name in the Usage of \"Echo\" (allowed: id)",
		p + ":14: do `t`.`X`: package \"example.com/funcsmod/toulmin\" has no Funcs; TANGO can call only functions listed in Funcs",
		p + ":19: do `c`.`Gate`: \"Gate\" in Funcs of package \"example.com/funcsmod/calls\" is a rule function; a do statement needs a do function",
		p + ":19: do `c`.`Gate`: argument \"a\" is not an in: name in the Usage of \"Gate\" (allowed: none)",
	}
	got := strings.Split(err.Error(), "\n")
	if len(got) != len(want) {
		t.Fatalf("got %d errors, want %d:\n%s", len(got), len(want), err)
	}
	for i := range want {
		if !strings.HasPrefix(got[i], want[i]) || (i > 2 && got[i] != want[i]) {
			t.Errorf("error %d:\n got  %s\n want %s", i, got[i], want[i])
		}
	}
	if err := CheckFuncs(&ast.Document{Path: p, Cases: []ast.Case{{Name: "n"}}}); err != nil {
		t.Errorf("document without aliased calls: %v", err)
	}
}
