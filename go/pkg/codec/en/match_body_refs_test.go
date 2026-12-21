//ff:func feature=tangdown type=parser control=sequence
//ff:what TestMatchBodyRefs — assign interleaved run/check slots and reject a name mismatch
package en

import (
	"reflect"
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/codec/scan"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// TestMatchBodyRefs feeds a Provides body whose run/check lines interleave and
// checks each body line gets the right per-kind slot index, then checks that a
// backtick name disagreeing with the AST slice is reported as a drift error. It
// also feeds a Subject section ahead of the Provides body to cover the skip branch
// (a recognized but non-body section, and an unrecognized section, are both passed
// over without being dispatched to matchSectionBodies).
func TestMatchBodyRefs(t *testing.T) {
	src := []byte("## tangdown:Subject\n" +
		"- this document is `x` of `p`\n" +
		"## tangdown:Bogus\n" +
		"- unrecognized section\n" +
		"## tangdown:Provides\n" +
		"- provides `ep`\n" +
		"  - run `a`\n" +
		"  - check `b`\n" +
		"  - run `c`\n")
	_, secs := scan.ScanSections(scan.ScanLines(src))

	a := &ast.Document{Provides: []ast.Endpoint{{
		Name:   "ep",
		Line:   6,
		Runs:   []string{"a", "c"},
		Checks: []string{"b"},
	}}}
	got := map[int]doc.StmtRef{}
	if err := matchBodyRefs(a, secs, got); err != nil {
		t.Fatalf("matchBodyRefs: %v", err)
	}
	want := map[int]doc.StmtRef{
		7: {Sec: tangine.SectionProvides, Path: []int{0, 1, 0}},
		8: {Sec: tangine.SectionProvides, Path: []int{0, 2, 0}},
		9: {Sec: tangine.SectionProvides, Path: []int{0, 1, 1}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("matchBodyRefs slots\n got %v\nwant %v", got, want)
	}

	bad := &ast.Document{Provides: []ast.Endpoint{{
		Name: "ep",
		Line: 6,
		Runs: []string{"wrong", "c"},
	}}}
	if err := matchBodyRefs(bad, secs, map[int]doc.StmtRef{}); err == nil {
		t.Fatal("matchBodyRefs accepted a run name that disagrees with the AST")
	}
}
