//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what TestDiagnosePackage — the package check over the testdata packages: codes, documents and lines of every diagnostic
package registry

import (
	"fmt"
	"reflect"
	"testing"
)

func TestDiagnosePackage(t *testing.T) {
	tests := []struct {
		dir  string
		want []string // "code path:line"
	}{
		// Two documents (EN and KO) of one package use each other's cases, a
		// plain relative See names a TANGDOWN package, a local `log` directory
		// shadows the Go standard library, and a README is not a document.
		{"shop", nil},
		{"admin", nil},
		{"geulonly", nil},
		{"nodocs", nil},
		{"mismatch", []string{"TGV-029 testdata/mismatch/b.md:2", "TGL-005 testdata/mismatch/b.md:2"}},
		{"dupes", []string{"TGV-030 testdata/dupes/b.md:5", "TGV-030 testdata/dupes/b.md:8", "TGV-030 testdata/dupes/b.md:11", "TGV-031 testdata/dupes/b.md:2"}},
		{"badref", []string{"TGV-009 testdata/badref/a.md:10", "TGV-028 testdata/badref/a.md:11", "TGV-028 testdata/badref/a.md:12"}},
		// The p/q cycle inside b.md is the single-document rule's; x/y spans a.md and b.md.
		{"sibcycle", []string{"TGV-027 testdata/sibcycle/b.md:7", "TGV-027 testdata/sibcycle/a.md:5"}},
		{"cyc_a", []string{"TGV-027 testdata/cyc_a/a.md:8", "TGV-032 testdata/cyc_b/b.md:5"}},
		{"brokenref", []string{"TGV-032 testdata/brokenref/a.md:5"}},
		{"parseerr", []string{"TGP-005 testdata/parseerr/x.md:1"}},
		{"geulbad", []string{"TGV-032 testdata/geulbad/bad.geul:0"}},
		{"nope", []string{"TGV-032 testdata/nope:0"}},
	}
	for _, tt := range tests {
		var got []string
		for _, d := range DiagnosePackage("testdata/" + tt.dir) {
			got = append(got, fmt.Sprintf("%s %s:%d", d.Code, d.Path, d.Pos.Line))
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: got %q, want %q", tt.dir, got, tt.want)
		}
	}
}
