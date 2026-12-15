//ff:func feature=tango type=codegen control=sequence
//ff:what TestBuildAliasImports — tests buildAliasImports for no-alias, seen-alias, and unseen-alias branches
package gen

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestBuildAliasImports(t *testing.T) {
	t.Run("no aliases", func(t *testing.T) {
		doc := &ast.Document{}
		specs := buildAliasImports(doc, nil)
		if len(specs) != 0 {
			t.Errorf("expected no import specs, got %+v", specs)
		}
	})

	t.Run("seen and unseen aliases", func(t *testing.T) {
		ref := &ast.Ref{Alias: "known", Name: "f"}
		unseenRef := &ast.Ref{Alias: "unseen", Name: "g"}
		doc := &ast.Document{
			Sees: []ast.See{
				{Alias: "known", Package: "external/pkg"},
			},
			Provides: []ast.Endpoint{
				{
					Execs: []ast.Exec{
						{Func: ref},
						{Func: unseenRef},
					},
				},
			},
		}
		specs := buildAliasImports(doc, nil)
		if len(specs) != 2 {
			t.Fatalf("expected 2 import specs, got %+v", specs)
		}
		// aliases sorted: "known" < "unseen"
		if specs[0].Alias != "known" || specs[0].Path != "external/pkg" {
			t.Errorf("expected known alias with See path, got %+v", specs[0])
		}
		if specs[1].Alias != "unseen" || specs[1].Path != "github.com/toulminhq/tangocore/go/pkg/unseen" {
			t.Errorf("expected unseen alias with default tango/ path, got %+v", specs[1])
		}
	})
}
