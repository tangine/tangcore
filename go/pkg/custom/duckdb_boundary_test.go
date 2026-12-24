//ff:func feature=custom type=test control=iteration dimension=1
//ff:what TestDuckDBBoundary — 모듈을 흉내 낸 경로·패키지와 커스텀 코드의 우회를 거부한다
package custom

import (
	"testing"
)

func TestDuckDBBoundary(t *testing.T) {
	src := "package duckdb\nimport _ \"database/sql\"\nimport _ \"" + duckDBDriver + "\"\n"
	for _, files := range []map[string]string{
		{"go.mod": "module github.com/tangine/tangmodel/go\n", "pkg/duckdb/read.go": src},
		{"go.mod": "module github.com/tangine/tangmodel/go\n", "pkg/duckdb/go.mod": "module example.org/other\n", "pkg/duckdb/read.go": src},
		{"go.mod": "module " + duckDBModule + "x\n", "read.go": src},
		{"go.mod": "module " + duckDBModule + "\n", "read.go": "package other\nimport _ \"database/sql\"\nimport _ \"" + duckDBDriver + "\"\n"},
		{"go.mod": "module " + tangstdModule + "\n", "duckdb/go.mod": "module " + duckDBModule + "\n", "duckdb/read.go": src},
	} {
		if _, got := ParseDir(writeTree(t, files)); len(got) != 2 || got[0].Code != CodeDBImport || got[1].Code != CodeDBImport {
			t.Fatalf("invalid SQL model boundary %v: %v", files, got)
		}
	}
	src += "import _ \"" + duckDBModule + "\"\n"
	for _, files := range []map[string]string{
		{"go.mod": "module example.org/app\n", "duckdb/go.mod": "module " + duckDBModule + "\n", "duckdb/read.go": src},
		{"manifest.yaml": "", "go.mod": "module " + duckDBModule + "\n", "internal/duckdb/read.go": src},
	} {
		if _, got := ParseDir(writeTree(t, files)); len(got) != 3 || got[0].Code != CodeIO || got[1].Code != CodeIO || got[2].Code != CodeIO {
			t.Fatalf("custom SQL access %v: %v", files, got)
		}
	}
}
