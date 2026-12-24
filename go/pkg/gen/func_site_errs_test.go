//ff:func feature=tangdown type=validator control=sequence
//ff:what TestFuncSiteErrs — unreadable package (a Problem), no Funcs, unlisted name, kind mismatch, unknown kind, Usage name checks
package gen

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
)

func TestFuncSiteErrs(t *testing.T) {
	site := funcSite{At: ast.Span{Line: 7}, Label: "do", Role: "a do statement", Ref: &ast.Ref{Alias: "a", Name: "F"}, Want: funcKindDo,
		Args: []ast.DoArg{{Name: "x"}}}
	const where = "doc.md:7: do `a`.`F`"
	if errs := funcSiteErrs("doc.md", site, &funcsTable{ImportPath: "ex/p", Problem: "cannot locate"}); errs != nil {
		t.Errorf("table with a Problem: got %v", errs)
	}
	errs := funcSiteErrs("doc.md", site, &funcsTable{ImportPath: "ex/p"})
	if len(errs) != 1 || errs[0].Code != diag.CodeFuncsMissing || errs[:1].Error() != where+`: package "ex/p" has no Funcs; TANGDOWN can call only functions listed in Funcs` {
		t.Errorf("undeclared: got %v", errs)
	}
	tbl := &funcsTable{ImportPath: "ex/p", Declared: true, Entries: map[string]funcsEntry{"H": {}, "G": {}}}
	errs = funcSiteErrs("doc.md", site, tbl)
	if len(errs) != 1 || errs[0].Code != diag.CodeFuncUnlisted || errs[:1].Error() != where+`: "F" is not listed in Funcs of package "ex/p" (listed: G, H)` {
		t.Errorf("unlisted: got %v", errs)
	}
	tbl.Entries["F"] = funcsEntry{Kind: funcKindRule, In: []string{"y"}, UsageKnown: true}
	errs = funcSiteErrs("doc.md", site, tbl)
	want := []string{
		where + `: "F" in Funcs of package "ex/p" is a rule function; a do statement needs a do function`,
		where + `: argument "x" is not an in: name in the Usage of "F" (allowed: y)`,
	}
	if len(errs) != 2 || errs[:1].Error() != want[0] || errs[1:2].Error() != want[1] || errs[0].Code != diag.CodeFuncKind || errs[1].Code != diag.CodeFuncInName {
		t.Errorf("rule with Usage: got %v, want %v", errs, want)
	}
	tbl.Entries["F"] = funcsEntry{Kind: funcKindUnknown, In: []string{"y"}}
	if errs := funcSiteErrs("doc.md", site, tbl); errs != nil {
		t.Errorf("unknown kind, unknown Usage: got %v", errs)
	}
	tbl.Entries["F"] = funcsEntry{Kind: funcKindDo, In: []string{"x"}, UsageKnown: true}
	if errs := funcSiteErrs("doc.md", site, tbl); errs != nil {
		t.Errorf("matching do: got %v", errs)
	}
}
