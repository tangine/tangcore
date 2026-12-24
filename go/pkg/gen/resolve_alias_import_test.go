//ff:func feature=tangdown type=codegen control=sequence
//ff:what TestResolveAliasImport — a TANGDOWN-package alias by the registry's path, a Go alias by its See path or the tangdown/ default
package gen

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestResolveAliasImport(t *testing.T) {
	t.Run("TANGDOWN package alias takes the resolved import path", func(t *testing.T) {
		doc := &ast.Document{Sees: []ast.See{{Alias: "b", Package: "b"}}}
		spec := resolveAliasImport(doc, "b", map[string]string{"b": "example.com/m/b"})
		if spec != (importSpec{Alias: "b", Path: "example.com/m/b"}) {
			t.Errorf("spec = %+v", spec)
		}
	})

	t.Run("Go package alias with a See uses its package path", func(t *testing.T) {
		doc := &ast.Document{Sees: []ast.See{{Alias: "log", Package: "tangdown/log"}}}
		spec := resolveAliasImport(doc, "log", map[string]string{"other": "x"})
		if want := "github.com/tangine/tangcore/go/pkg/log"; spec.Path != want {
			t.Errorf("path = %q, want %q", spec.Path, want)
		}
	})

	t.Run("alias without a See falls back to tangdown/<alias>", func(t *testing.T) {
		spec := resolveAliasImport(&ast.Document{}, "foo", nil)
		if want := "github.com/tangine/tangcore/go/pkg/foo"; spec.Path != want {
			t.Errorf("path = %q, want %q", spec.Path, want)
		}
	})

	t.Run("keyword alias is imported under its pkg-suffixed name", func(t *testing.T) {
		doc := &ast.Document{Sees: []ast.See{{Alias: "error", Package: "tangstd/errors"}}}
		spec := resolveAliasImport(doc, "error", nil)
		if spec.Alias != "errorpkg" || spec.Path != "github.com/tangine/tangstd/go/pkg/errors" {
			t.Errorf("spec = %+v", spec)
		}
	})
}
