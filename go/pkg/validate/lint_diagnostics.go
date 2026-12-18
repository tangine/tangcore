//ff:func feature=tango type=validator control=sequence
//ff:what lintDiagnostics — every TGL warning of a Document, in rule order
package validate

import (
	"github.com/toulminhq/tangocore/go/internal/check"
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

// lintDiagnostics returns the warnings of doc: unguarded Internal do
// statements (TGL-001), certainty gates outside (50%, 100%] (TGL-002/003),
// then time-of-day schedules (TGL-004).
func lintDiagnostics(doc *ast.Document) diag.List {
	ctx := toulmin.NewContext()
	actions := map[string]any{}
	ctx.Set("actions", actions)
	var out diag.List
	actions["unguardedDoWarnings"] = func() error { out = append(out, unguardedDoWarnings(doc)...); return nil }
	actions["certaintyGateWarnings"] = func() error { out = append(out, certaintyGateWarnings(doc)...); return nil }
	actions["clockScheduleWarnings"] = func() error { out = append(out, clockScheduleWarnings(doc)...); return nil }
	actions["fixedEdgeWarnings"] = func() error { out = append(out, fixedEdgeWarnings(doc)...); return nil }
	if err := check.LintDocument(ctx, nil); err != nil {
		panic(err)
	}
	return out
}
