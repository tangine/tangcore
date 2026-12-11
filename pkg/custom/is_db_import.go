//ff:func feature=custom type=rule control=sequence
//ff:what isDBImport — import 경로가 SQL DB 접근 패키지(dbImports와 그 하위)이고 pgtype 값 형이 아닌지(TSV-012)
package custom

// isDBImport reports whether path is a SQL database access package: one
// of dbImports or below one, and not pgx's value types
// (ioImportsAllowed) or below them.
func isDBImport(path string) bool {
	return underPath(path, dbImports) && !underPath(path, ioImportsAllowed)
}
