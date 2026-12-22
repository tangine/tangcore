//ff:func feature=tangdown type=codegen control=sequence
//ff:what generateDocument — check calls against Funcs, snapshot file definitions, then emit one document as one formatted Go file (shared helpers inline or not)
package gen

import (
	"fmt"
	"strings"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/materialize"
)

// generateDocument generates the Go file of doc after checking every
// alias-qualified call against its package's Funcs (CheckFuncs) and eagerly
// snapshotting file definitions: definitions, the Checking rule funcs, case
// graph builders, provided endpoints and internal triggers, in that order
// (Rules entries are checked, buildRules, and render no code). With
// inlineHelpers the shared tangdown* helper the document needs
// (writeSharedHelpers) follows the definitions — a single-document package;
// dynamic case options also require fmt for validation errors.
// Without them the file holds only the document's own declarations, and the
// package's helper file (renderHelperFile) supplies the helper.
// Case nodes register their using functions directly, so the tangine engine
// memoizes them (within one Context generation) and traces show the host
// function's own name. The See aliases naming TANGDOWN packages are imported by
// opts.Imports.
func generateDocument(doc *ast.Document, opts GenerateOptions, inlineHelpers bool) (string, error) {
	cache := map[string]*funcsTable{}
	if err := checkFuncs(doc, cache); err != nil {
		return "", err
	}
	doc = bindProvides(doc, cache)
	materialized, err := materialize.Lists(doc, opts.Loaders)
	if err != nil {
		return "", err
	}
	lists := snapshotLists(materialized)
	gc := &genContext{Doc: doc, Flags: collectFlags(doc), Rules: indexRulesByName(doc.Rules), Imports: opts.Imports}
	imports := docImports(gc)
	var body strings.Builder
	gc.Defs = buildDefinitions(&body, doc.Defs, lists)
	if inlineHelpers {
		if gc.Flags.DynamicOptions {
			imports = append(imports, importSpec{Alias: "tangdownFmt", Path: "fmt"})
		}
		writeSharedHelpers(&body, gc.Flags)
	}
	if err := buildRules(doc.Rules); err != nil {
		return "", err
	}
	gc.CheckWrappers = buildCheckingWrappers(&body, doc)
	if err := buildCases(&body, gc); err != nil {
		return "", err
	}
	if err := buildProvides(&body, gc); err != nil {
		return "", err
	}
	if err := buildInternals(&body, gc); err != nil {
		return "", err
	}
	var out strings.Builder
	writeHeader(&out, doc.Package)
	if len(imports) > 0 {
		writeImportBlock(&out, imports)
	}
	fmt.Fprintln(&out)
	out.WriteString(body.String())
	return formatSource(out.String())
}
