//ff:func feature=tango type=analyzer control=sequence
//ff:what TestLoadFuncsTable — missing package and unreadable Funcs (a Problem), package without Funcs, readable Funcs
package gen

import (
	"strings"
	"testing"

	"github.com/toulminhq/tango/go/pkg/ast"
)

func TestLoadFuncsTable(t *testing.T) {
	doc := &ast.Document{
		Path: "testdata/funcsmod/policy.md",
		Sees: []ast.See{
			{Alias: "c", Package: "example.com/funcsmod/calls"},
			{Alias: "t", Package: "example.com/funcsmod/toulmin"},
			{Alias: "d", Package: "example.com/funcsmod/dynamic"},
			{Alias: "m", Package: "example.com/funcsmod/missing"},
		},
	}
	if got := loadFuncsTable(doc, "m"); got.Problem == "" || got.Declared || got.Entries != nil || strings.Contains(got.Problem, "\n") {
		t.Errorf("missing: got %+v, want a one-line Problem", got)
	}
	if got := loadFuncsTable(doc, "d"); !got.Declared || got.Entries != nil || got.Problem != `Funcs of Go package "example.com/funcsmod/dynamic" cannot be read statically: it must be a map literal (toulmin.Registry{…}) whose keys are string literals` {
		t.Errorf("dynamic: got %+v", got)
	}
	got := loadFuncsTable(doc, "t")
	if got.Problem != "" || got.Declared || got.ImportPath != "example.com/funcsmod/toulmin" || got.Entries != nil {
		t.Errorf("toulmin: got %+v", got)
	}
	got = loadFuncsTable(doc, "c")
	if got.Problem != "" || !got.Declared || got.ImportPath != "example.com/funcsmod/calls" || len(got.Entries) != 6 {
		t.Fatalf("calls: got %+v", got)
	}
	if e := got.Entries["Respond"]; e.Kind != funcKindDo || !e.UsageKnown || len(e.In) != 2 || len(e.Out) != 1 {
		t.Errorf("calls Respond: got %+v", e)
	}
}
