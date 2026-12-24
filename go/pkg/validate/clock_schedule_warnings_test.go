//ff:func feature=tangdown type=validator control=sequence
//ff:what TestClockScheduleWarnings — Lint flags a time-of-day every schedule, not a duration or an on trigger
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestClockScheduleWarnings(t *testing.T) {
	doc := &ast.Document{Path: "x.geul", Internals: []ast.Internal{
		{Kind: ast.EveryTick, Interval: "7:00", Line: 3},
		{Kind: ast.EveryTick, Interval: "30s", Line: 4},
		{Kind: ast.OnEvent, Event: "7:00", Line: 5},
	}}
	got := clockScheduleWarnings(doc)
	want := "x.geul:3: warning: every 7:00: time-of-day schedule is not supported by gen (only durations such as 30s or 1hour)"
	if len(got) != 1 || got[:1].Error() != want {
		t.Fatalf("got %q, want [%q]", got, want)
	}
	if lint := Lint(doc); len(lint) != 1 || lint[0] != want {
		t.Fatalf("Lint = %q", lint)
	}
}
