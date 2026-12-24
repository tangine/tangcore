//ff:func feature=custom type=rule control=iteration dimension=2
//ff:what dbImportDiags — std: 패키지의 import마다 DB 접근 패키지를 직접 부르거나 읽은 다른 패키지를 거쳐 닿으면 그 import에 TSV-012(사슬을 문구에)
package custom

import (
	"fmt"
	"strings"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// dbImportDiags reports TSV-012 at every import of pkgs that is a SQL
// database access package (isDBImport), or a package read in the same
// run (by its Path, the import path in a module) that reaches one
// (dbImportChain); the message gives the chain. Files of a test are
// never read, so their imports never count.
func dbImportDiags(pkgs []Package) []diagnostic.Diagnostic {
	imports := map[string][]Import{}
	for _, p := range pkgs {
		imports[p.Path] = p.Imports
	}
	var diags []diagnostic.Diagnostic
	for _, p := range pkgs {
		model := isDuckDBModel(p)
		for _, imp := range p.Imports {
			if model && (imp.Path == "database/sql" || imp.Path == duckDBDriver) {
				continue
			}
			chain := []string{p.Path, imp.Path}
			if _, read := imports[imp.Path]; read && !isDBImport(imp.Path) {
				chain = append([]string{p.Path}, dbImportChain(imp.Path, imports, map[string]bool{})...)
			}
			if !isDBImport(chain[len(chain)-1]) {
				continue
			}
			diags = append(diags, newDiagnostic(imp.Pos, CodeDBImport, fmt.Sprintf("%s imports %q, which accesses a database (%s); %s", p.Path, imp.Path, strings.Join(chain, " → "), dbRoute)))
		}
	}
	return diags
}
