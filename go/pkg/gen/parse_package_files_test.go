//ff:func feature=tangdown type=analyzer control=sequence
//ff:what TestParsePackageFiles — unknown package, a file that does not parse, non-test files of a package
package gen

import (
	"strings"
	"testing"
)

func TestParsePackageFiles(t *testing.T) {
	const dir = "testdata/funcsmod"
	if got, err := parsePackageFiles(dir, "example.com/funcsmod/missing"); got != nil || err == nil || !strings.HasPrefix(err.Error(), `cannot locate Go package "example.com/funcsmod/missing": `) {
		t.Errorf("missing: got %d files, err %v", len(got), err)
	}
	if got, err := parsePackageFiles(dir, "example.com/funcsmod/broken"); got != nil || err == nil || !strings.HasPrefix(err.Error(), `the Go package "example.com/funcsmod/broken" does not parse: `) {
		t.Errorf("broken: got %d files, err %v", len(got), err)
	}
	got, err := parsePackageFiles(dir, "example.com/funcsmod/calls")
	if err != nil || len(got) != 2 || got[0].Name.Name != "calls" || got[1].Name.Name != "calls" {
		t.Fatalf("calls: got %d files, err %v, want 2 (fns.go, funcs.go; fns_test.go skipped)", len(got), err)
	}
}
