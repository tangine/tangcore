//ff:func feature=custom type=test control=sequence
//ff:what TestDuckDBModel — 독립 SQL 모델 루트의 DB 접근만 허용하고 일반·하위 패키지와 다른 드라이버는 거부한다
package custom

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestDuckDBModel(t *testing.T) {
	root := writeTree(t, map[string]string{
		"go.mod":                "module github.com/toulminhq/tangomodel/go\n",
		"duckdb/go.mod":         "module " + duckDBModule + "\n",
		"duckdb/read.go":        "package duckdb\nimport \"database/sql\"\nimport driver \"" + duckDBDriver + "\"\n",
		"duckdb/wrong.go":       "package duckdb\nimport _ \"github.com/lib/pq\"\n",
		"duckdb/helper/q.go":    "package helper\nimport _ \"database/sql\"\n",
		"duckdb/interface.yaml": "canonical_queries: []\n",
		"cache/cache.go":        "package cache\nimport _ \"" + duckDBModule + "\"\n",
		"other/other.go":        "package other\nimport _ \"github.com/toulminhq/tangomodel/go/cache\"\n",
		"session/session.go":    "package session\nimport _ \"" + duckDBDriver + "\"\n",
	})
	_, diags := ParseDir(root)
	want := []string{
		"cache/cache.go:2:10 " + CodeDBImport,
		"duckdb/helper/q.go:2:10 " + CodeDBImport,
		"duckdb/interface.yaml:1:1 " + CodeDBContract,
		"duckdb/wrong.go:2:10 " + CodeDBImport,
		"other/other.go:2:10 " + CodeDBImport,
		"session/session.go:2:10 " + CodeDBImport,
	}
	if got := diagCodes(root, diags); !slices.Equal(got, want) {
		t.Fatalf("parent scan = %v, want %v", got, want)
	}
	if _, diags := ParseDir(filepath.Join(root, "duckdb")); !slices.Equal(diagCodes(root, diags), want[1:4]) {
		t.Fatalf("SQL module scan = %v", diags)
	}
	if _, diags := ParseDir(filepath.Join(root, "cache")); len(diags) != 1 || diags[0].Code != CodeDBImport {
		t.Fatalf("isolated consumer = %v", diags)
	}
}
