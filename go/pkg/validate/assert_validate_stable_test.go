//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what assertValidateStable — test helper: parses src and asserts Validate yields want on every one of 50 runs
package validate

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/parser"
)

// assertValidateStable parses src as path and checks that Validate returns
// exactly want ("" meaning nil) on 50 consecutive runs, so map-order
// nondeterminism in any check is caught.
func assertValidateStable(t *testing.T, src, path, want string) {
	t.Helper()
	doc, err := parser.ParseSource(src, path)
	if err != nil {
		t.Fatalf("ParseSource: %v", err)
	}
	for i := 0; i < 50; i++ {
		got := ""
		if verr := Validate(doc); verr != nil {
			got = verr.Error()
		}
		if got != want {
			t.Fatalf("run %d: Validate =\n%s\nwant\n%s", i, got, want)
		}
	}
}
