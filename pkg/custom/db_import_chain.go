//ff:func feature=custom type=rule control=iteration dimension=1
//ff:what dbImportChain — 읽은 패키지에서 다른 읽은 패키지를 거쳐 SQL DB 접근 패키지에 닿는 import 사슬(없으면 nil)
package custom

// dbImportChain returns the import chain from package pkg (an import
// path, a key of imports) to the first SQL database access package it
// reaches, directly or through other packages read in the same run, e.g.
// [a, b, database/sql]; nil when there is none. seen guards against
// cycles.
func dbImportChain(pkg string, imports map[string][]Import, seen map[string]bool) []string {
	if seen[pkg] {
		return nil
	}
	seen[pkg] = true
	for _, imp := range imports[pkg] {
		if isDBImport(imp.Path) {
			return []string{pkg, imp.Path}
		}
		if _, read := imports[imp.Path]; !read {
			continue
		}
		if chain := dbImportChain(imp.Path, imports, seen); chain != nil {
			return append([]string{pkg}, chain...)
		}
	}
	return nil
}
