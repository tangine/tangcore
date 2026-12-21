//ff:func feature=tangdown type=validator control=sequence
//ff:what TestCheckInternalIntervals — only every triggers with a bad interval are reported
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestCheckInternalIntervals(t *testing.T) {
	doc := &ast.Document{Path: "x.geul", Internals: []ast.Internal{
		{Kind: ast.EveryTick, Interval: "banana", Line: 2},
		{Kind: ast.EveryTick, Interval: "30s", Line: 3},
		{Kind: ast.OnEvent, Event: "start", Line: 4},
	}}
	errs := checkInternalIntervals(doc)
	want := `x.geul:2: tangdown:Internal: every interval "banana" is neither a duration (e.g. 30s, 1hour) nor a time of day (e.g. 7:00)`
	if len(errs) != 1 || errs[0].Error() != want {
		t.Fatalf("got %v", errs)
	}
}
