//ff:func feature=custom type=test control=sequence
//ff:what dbImportDiags — tangostd 모듈: DB 접근 import는 직접이든 읽은 다른 패키지를 거치든 TSV-012(사슬을 문구에), pgtype·시험 파일은 허용, I/O 규칙(TSV-011)은 돌지 않는다. 다른 모듈은 custom이라 TSV-011
package custom

import (
	"slices"
	"strings"
	"testing"
)

func TestDBImportDiags(t *testing.T) {
	tree := func(module string) map[string]string {
		return map[string]string{
			"go.mod":           "module " + module + "\n\ngo 1.27\n",
			"a/a.go":           "package a\n\nimport _ \"" + module + "/b\"\n",
			"b/b.go":           "package b\n\nimport \"database/sql\"\n\nvar DB *sql.DB\n",
			"c/c.go":           "package c\n\nimport \"github.com/jackc/pgx/v5/pgtype\"\n\nvar T pgtype.Text\n",
			"c/c_test.go":      "package c\n\nimport \"github.com/lib/pq\"\n",
			"d/d.go":           "package d\n\nimport \"net/http\"\n\nvar C http.Client\n",
			"e/interface.yaml": "ports: []\n",
			"e/e.go":           "package e\n",
		}
	}
	std := writeTree(t, tree("github.com/toulminhq/tangostd/go"))
	pkgs, diags := ParseDir(std)
	if len(pkgs) != 5 || pkgs[0].Path != "github.com/toulminhq/tangostd/go/a" {
		t.Fatalf("packages %+v", pkgs)
	}
	want := []string{"a/a.go:3:10 " + CodeDBImport, "b/b.go:3:8 " + CodeDBImport}
	if got := diagCodes(std, diags); !slices.Equal(got, want) {
		t.Fatalf("std diags = %v, want %v", got, want)
	}
	if !strings.Contains(diags[0].Message, "github.com/toulminhq/tangostd/go/a → github.com/toulminhq/tangostd/go/b → database/sql") {
		t.Errorf("chain message: %s", diags[0].Message)
	}

	// Below the tangostd module (one package folder given) is std too.
	if _, d := ParseDir(std + "/b"); len(d) != 1 || d[0].Code != CodeDBImport {
		t.Errorf("std package folder: %v", d)
	}

	// Another module is custom: I/O rule, no database rules.
	other := writeTree(t, tree("example.com/app"))
	want = []string{"b/b.go:3:8 " + CodeIO, "d/d.go:3:8 " + CodeIO}
	if _, d := ParseDir(other); !slices.Equal(diagCodes(other, d), want) {
		t.Errorf("custom diags = %v, want %v", diagCodes(other, d), want)
	}
}
