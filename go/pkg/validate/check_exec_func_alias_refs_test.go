//ff:func feature=tango type=validator control=sequence
//ff:what TestCheckExecFuncAliasRefs — tests checkExecFuncAliasRefs for nil-func, empty-alias, declared-alias, and undeclared-alias branches, in cases and provides bodies
package validate

import (
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestCheckExecFuncAliasRefs(t *testing.T) {
	t.Run("NilFunc", func(t *testing.T) {
		doc := &ast.Document{
			Cases: []ast.Case{
				{
					Name: "x",
					Execs: []ast.Exec{
						{Func: nil, Line: 1},
					},
				},
			},
		}
		errs := checkExecFuncAliasRefs(doc)
		if len(errs) != 0 {
			t.Fatalf("expected no errors, got %v", errs)
		}
	})

	t.Run("EmptyAlias", func(t *testing.T) {
		doc := &ast.Document{
			Cases: []ast.Case{
				{
					Name: "x",
					Execs: []ast.Exec{
						{Func: &ast.Ref{Name: "fn"}, Line: 1},
					},
				},
			},
		}
		errs := checkExecFuncAliasRefs(doc)
		if len(errs) != 0 {
			t.Fatalf("expected no errors, got %v", errs)
		}
	})

	t.Run("DeclaredAlias", func(t *testing.T) {
		doc := &ast.Document{
			Sees: []ast.See{
				{Alias: "pkg"},
			},
			Cases: []ast.Case{
				{
					Name: "x",
					Execs: []ast.Exec{
						{Func: &ast.Ref{Alias: "pkg", Name: "fn"}, Line: 1},
					},
				},
			},
		}
		errs := checkExecFuncAliasRefs(doc)
		if len(errs) != 0 {
			t.Fatalf("expected no errors, got %v", errs)
		}
	})

	t.Run("ProvidesDo", func(t *testing.T) {
		doc := &ast.Document{
			Path: "a.md",
			Sees: []ast.See{{Alias: "pkg"}},
			Provides: []ast.Endpoint{
				{Name: "ep", Execs: []ast.Exec{
					{Func: nil, Line: 1},
					{Func: &ast.Ref{Name: "fn"}, Line: 2},
					{Func: &ast.Ref{Alias: "pkg", Name: "fn"}, Line: 3},
					{Func: &ast.Ref{Alias: "missing", Name: "fn"}, Line: 4},
				}},
			},
			Internals: []ast.Internal{{Line: 5, Execs: []ast.Exec{
				{Func: &ast.Ref{Alias: "pkg", Name: "fn"}, Line: 6},
				{Func: &ast.Ref{Alias: "gone", Name: "fn"}, Line: 7},
			}}},
		}
		errs := checkExecFuncAliasRefs(doc)
		if len(errs) != 2 || errs[0].Error() != `a.md:4: provides "ep": do references undeclared package alias "missing"` ||
			errs[1].Error() != `a.md:7: internal line 5: do references undeclared package alias "gone"` {
			t.Fatalf("expected the provides alias error at line 4 and the internal one at line 7, got %v", errs)
		}
	})

	t.Run("UndeclaredAlias", func(t *testing.T) {
		doc := &ast.Document{
			Cases: []ast.Case{
				{
					Name: "x",
					Execs: []ast.Exec{
						{Func: &ast.Ref{Alias: "missing", Name: "fn"}, Line: 4},
					},
				},
			},
		}
		errs := checkExecFuncAliasRefs(doc)
		if len(errs) != 1 {
			t.Fatalf("expected 1 error, got %v", errs)
		}
		if !strings.Contains(errs[0].Error(), "undeclared package alias") {
			t.Errorf("expected undeclared package alias error, got %v", errs[0])
		}
	})
}
