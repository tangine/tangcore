//ff:func feature=custom type=rule control=sequence
//ff:what isDuckDBModel — 별도 DuckDB SQL 모델의 모듈 루트 패키지만 식별한다
package custom

import (
	"os"
	"path/filepath"
)

// A parent scan derives import paths from the parent module. Check the
// package's own go.mod too, so a folder named duckdb cannot opt itself in.
func isDuckDBModel(p Package) bool {
	if p.Path != duckDBModule || p.Name != "duckdb" {
		return false
	}
	data, err := os.ReadFile(filepath.Join(p.Dir, "go.mod"))
	return err == nil && moduleLine(data) == duckDBModule
}
