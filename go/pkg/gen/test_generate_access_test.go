//ff:func feature=tango type=codegen control=iteration dimension=1
//ff:what TestGenerateAccess — the access control example's endpoint becomes a do func: required check, one judgment, when/when/unless calls
package gen

import (
	"go/format"
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/parser"
)

// TestGenerateAccess checks that the spec's access-control example generates
// cleanly formatted Go whose "access" endpoint is a do func: the required-field
// check, `can access` judged once (one tangoCaseVerdict call reused by all three
// do statements), the two when calls under `> 0` and the unless call under
// `<= 0`.
func TestGenerateAccess(t *testing.T) {
	doc, err := parser.Parse("../parser/testdata/access.md")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	src, err := Generate(doc)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if _, err := format.Source([]byte(src)); err != nil {
		t.Fatalf("re-format.Source: %v", err)
	}
	access := src[strings.Index(src, "func Access("):]
	if end := strings.Index(access, "\nfunc "); end >= 0 {
		access = access[:end]
	}
	for _, want := range []string{
		"func Access(ctx toulmin.Context, backing toulmin.Backing) error {",
		`tango.Required(ctx, "user")`,
		"canAccessVerdict, _, err := tangoCaseVerdict(canAccessGraph, ctx)",
		"if canAccessVerdict > 0 {\n\t\tif err := policy.Allow(ctx, nil); err != nil {",
		"if canAccessVerdict > 0 {\n\t\tif err := log.AccessResult(ctx, nil); err != nil {",
		"if canAccessVerdict <= 0 {\n\t\tif err := policy.Deny(ctx, nil); err != nil {",
	} {
		if !strings.Contains(access, want) {
			t.Errorf("access endpoint missing %q; got:\n%s", want, access)
		}
	}
	if n := strings.Count(access, "tangoCaseVerdict("); n != 1 {
		t.Errorf("can access judged %d times, want once; got:\n%s", n, access)
	}
}
