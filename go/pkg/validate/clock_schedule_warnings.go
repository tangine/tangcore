//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what clockScheduleWarnings — warns that a time-of-day every schedule is not supported by gen
package validate

import (
	"github.com/toulminhq/tangocore/go/internal/check"
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// clockScheduleWarnings warns about every `every <time of day>` trigger
// (`every 7:00`): valid TANGEUL, but the reference codegen supports only
// duration intervals (TANGEUL.en.md §Internal implementation note), so gen
// rejects it.
func clockScheduleWarnings(doc *ast.Document) diag.List {
	var warnings diag.List
	for _, in := range doc.Internals {
		if violates(check.CheckingClockschedule, map[string]any{"periodic": in.Kind == ast.EveryTick, "clock": isClockTime(in.Interval)}) {
			warnings = append(warnings, warnAt(doc.Path, internalAt(in), diag.CodeClockSchedule,
				"every %s: time-of-day schedule is not supported by gen (only durations such as 30s or 1hour)",
				in.Interval))
		}
	}
	return warnings
}
