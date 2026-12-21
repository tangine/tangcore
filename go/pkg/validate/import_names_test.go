//ff:func feature=tangdown type=validator control=iteration dimension=2
//ff:what TestImportNames — importNames covers every import name gen binds, across feature-rich documents and a keyword-named See alias
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/gen"
	"github.com/tangine/tangcore/go/pkg/parser"
)

// TestImportNames checks that validate's importNames is a superset of
// gen.ImportNames for documents exercising every gated import (every ticks,
// once, See aliases) and for See
// aliases `error` and `type`, which both sides import as errorpkg / typepkg.
func TestImportNames(t *testing.T) {
	var docs []*ast.Document
	for _, path := range []string{"../parser/testdata/transfer.md", "../parser/testdata/grounded.md", "../parser/testdata/supersede_level.md", "../../test/factory-line-cascade.md", "../../test/newsletter-tick-fixed.md"} {
		doc, err := parser.Parse(path)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		docs = append(docs, doc)
	}
	renamed, err := parser.ParseSource("## tangdown:Subject\n- this document is `t` of `p`\n\n## tangdown:See\n- see `error` from `x/errors`\n- see `type` from `x/type`\n\n"+
		"## tangdown:Cases\n- in case of `c`\n  1. `a` is a general rule using `error`.`isA`\n  2. `b` is a counter rule checking `type`.`isB`\n", "r.md")
	if err != nil {
		t.Fatalf("r.md: %v", err)
	}
	docs = append(docs, renamed)
	for _, doc := range docs {
		have := make(map[string]bool)
		for _, n := range importNames(doc) {
			have[n] = true
		}
		for _, n := range gen.ImportNames(doc) {
			if !have[n] {
				t.Errorf("%s: gen imports %q, importNames misses it", doc.Path, n)
			}
		}
	}
	if got := gen.ImportNames(renamed); len(got) != 3 || got[0] != "errorpkg" || got[2] != "typepkg" {
		t.Errorf("gen.ImportNames(r.md) = %v, want [errorpkg tangine typepkg]", got)
	}
}
