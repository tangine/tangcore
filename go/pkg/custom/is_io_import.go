//ff:func feature=custom type=rule control=sequence
//ff:what isIOImport — import 경로가 I/O 패키지(ioImports와 그 하위)이고 허용 예외(pgtype)가 아닌지(TSV-011)
package custom

// isIOImport reports whether a custom function may not import path: it is
// a database import or an I/O package listed in ioImports or below one.
func isIOImport(path string) bool {
	return isDBImport(path) || underPath(path, ioImports)
}
