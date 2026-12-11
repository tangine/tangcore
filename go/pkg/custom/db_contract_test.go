//ff:func feature=custom type=test control=sequence
//ff:what dbContract — interface.yaml의 DB 계약 표시 다섯 가지를 각각 처음 맞은 곳에 TSV-013으로, 깨끗한 파일은 진단 없음, 못 읽으면 TSP-001. std가 아니면 interface.yaml을 보지 않는다
package custom

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestDBContract(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"bad.yaml": "ports:\n  - name: X\n    when: manifest.cache.backend == \"postgres\"\n    query:\n      cardinality: one\n" +
			"canonical_ddl: |\n  CREATE TABLE t (k TEXT);\ncanonical_queries: |\n  SELECT v FROM t WHERE k = @k;\n",
		"clean.yaml": "version: 1\npackage: p\ndescription: \"DB-free\"\nports: []\n",
	})
	want := []string{"bad.yaml:4:1 " + CodeDBContract, "bad.yaml:6:1 " + CodeDBContract, "bad.yaml:7:3 " + CodeDBContract, "bad.yaml:9:3 " + CodeDBContract, "bad.yaml:3:38 " + CodeDBContract}
	if got := diagCodes(dir, dbContract(filepath.Join(dir, "bad.yaml"))); !slices.Equal(got, want) {
		t.Errorf("bad = %v, want %v", got, want)
	}
	if d := dbContract(filepath.Join(dir, "clean.yaml")); d != nil {
		t.Errorf("clean = %v", d)
	}
	if d := dbContract(filepath.Join(dir, "none.yaml")); len(d) != 1 || d[0].Code != CodeRead {
		t.Errorf("missing = %v", d)
	}

	// Outside the tangostd module interface.yaml is not read.
	app := writeTree(t, map[string]string{"go.mod": "module example.com/app\n", "p/p.go": "package p\n", "p/interface.yaml": "query: x\n"})
	if _, d := ParseDir(app); len(d) != 0 {
		t.Errorf("custom interface.yaml: %v", d)
	}
}
