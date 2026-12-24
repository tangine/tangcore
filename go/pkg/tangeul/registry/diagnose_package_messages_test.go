//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what TestDiagnosePackageMessages — the wording of the package-level diagnostics
package registry

import (
	"testing"
)

func TestDiagnosePackageMessages(t *testing.T) {
	cases := map[string]string{
		"mismatch":  `testdata/mismatch/b.md:2: package "other" differs from package "mismatch" declared by testdata/mismatch/a.md in the same directory`,
		"dupes":     `testdata/dupes/b.md:5: definition "limit" is also declared by testdata/dupes/a.md of the same package`,
		"sibcycle":  `testdata/sibcycle/b.md:7: checking cycle detected at "p": "p" -> "q" -> "p"`,
		"cyc_a":     `testdata/cyc_a/a.md:8: checking cycle across documents at "testdata/cyc_a/a.md#x": "testdata/cyc_a/a.md#x" -> "testdata/cyc_b/b.md#y" -> "testdata/cyc_a/a.md#x"`,
		"brokenref": `testdata/brokenref/a.md:5: see "b": cannot read TANGDOWN package "testdata/broken": document cannot be read: testdata/broken/x.md:1: at least one of tangdown:Cases, tangdown:Provides, tangdown:Internal sections is required`,
	}
	for dir, want := range cases {
		if got := DiagnosePackage("testdata/" + dir)[:1].Error(); got != want {
			t.Errorf("%s:\n got %s\nwant %s", dir, got, want)
		}
	}
	list := DiagnosePackage("testdata/cyc_a")
	if got, want := list[1:2].Error(), `testdata/cyc_b/b.md:5: see "a": TANGDOWN package load cycle: "testdata/cyc_a" -> "testdata/cyc_b" -> "testdata/cyc_a"`; got != want {
		t.Errorf("load cycle:\n got %s\nwant %s", got, want)
	}
	list = DiagnosePackage("testdata/mismatch")
	if got, want := list[1:2].Error(), `testdata/mismatch/b.md:2: warning: package "other" differs from its directory name "mismatch"`; got != want {
		t.Errorf("dir name:\n got %s\nwant %s", got, want)
	}
	list = DiagnosePackage("testdata/dupes")
	if got, want := list[3:4].Error(), `testdata/dupes/b.md:2: document name "a" is also declared by testdata/dupes/a.md of the same package`; got != want {
		t.Errorf("document name:\n got %s\nwant %s", got, want)
	}
}
