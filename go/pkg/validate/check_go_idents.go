//ff:func feature=tangdown type=validator control=sequence pattern=error-collection
//ff:what checkGoIdents — rejects names gen would turn into uncompilable Go (nameless, colliding, reserved, shadowing)
package validate

import (
	"github.com/tangine/tangcore/go/internal/check"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// checkGoIdents predicts, with gen's own name-to-identifier functions, every
// Go identifier the generated file would contain and rejects the names that
// would make it fail to compile: names with no identifier, collisions at
// package scope, inside a case builder or inside a struct, Go keywords and
// reserved names, shadowed later references, and an unusable package name.
// Passing it is what makes "check ok" imply "gen output builds".
func checkGoIdents(doc *ast.Document, pkgCases map[string]bool) []error {
	ctx := tangine.NewContext()
	actions := map[string]any{}
	ctx.Set("actions", actions)
	var out []error
	actions["checkSubjectPackage"] = func() error { out = append(out, checkSubjectPackage(doc)...); return nil }
	actions["checkNamelessNames"] = func() error { out = append(out, checkNamelessNames(doc)...); return nil }
	actions["checkPackageIdents"] = func() error { out = append(out, checkPackageIdents(doc)...); return nil }
	actions["checkCaseLocalIdents"] = func() error { out = append(out, checkCaseLocalIdents(doc, pkgCases)...); return nil }
	actions["checkStructFieldIdents"] = func() error { out = append(out, checkStructFieldIdents(doc)...); return nil }
	if err := check.ValidateIdentifiers(ctx, nil); err != nil {
		panic(err)
	}
	return out
}
