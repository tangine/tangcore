//ff:func feature=tango type=validator control=iteration dimension=2 pattern=error-collection
//ff:what bodyOrderDiags — TGV-041 for one body: every context key a step reads before it can be there
package registry

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// bodyOrderDiags reports (TGV-041) each context key that a do statement of
// body (named label, of document d of package p; steps in run order) reads
// where readProblem finds it may not be there: its arguments, and the rule
// arguments of the case its condition judges first at that step. A key is
// reported once per step, at the first read (the argument value, or the
// condition for a case's reads; the statement when the parser gave no
// position).
func bodyOrderDiags(p *tangoPackage, d *packageDoc, label string, steps []bodyStep, host map[string]bool) diag.List {
	steps = expandSystemSteps(d, steps)
	writes, requires := firstSteps(visibleSteps(steps, nil))
	judged := make(map[string]bool)
	var out diag.List
	for i, s := range steps {
		if s.Exec == nil {
			continue
		}
		visible := writes
		if len(s.Exec.Each) > 0 {
			visible, _ = firstSteps(visibleSteps(steps, s.Exec.Each))
		}
		done := make(map[string]bool)
		for _, r := range stepCtxReads(p, d, s.Exec, judged) {
			why := readProblem(r.Key, i+1, visible, requires, host)
			if why == "" || done[r.Key] {
				continue
			}
			done[r.Key] = true
			stmt := ast.Span{Line: s.Exec.Line, Col: s.Exec.Col, EndLine: s.Exec.EndLine, EndCol: s.Exec.EndCol}
			out = append(out, located(diag.Errorf(diag.CodeContextReadOrder, d.Path, s.Exec.Line, "step %d of %s reads context key %q (%s) %s", i+1, label, r.Key, r.Via, why), r.At, stmt))
		}
	}
	return out
}

// Expand the first tick at its call site. Phase gates read a snapshot,
// so they do not cause a second evaluation of a condition case.
func expandSystemSteps(d *packageDoc, steps []bodyStep) []bodyStep {
	if d == nil || d.AST == nil || len(d.AST.Systems) == 0 {
		return steps
	}
	systems := map[string]ast.System{}
	for _, sys := range d.AST.Systems {
		systems[sys.Name] = sys
	}
	var out []bodyStep
	for _, s := range steps {
		if s.Exec == nil || s.Exec.System == "" {
			out = append(out, s)
			continue
		}
		sys := systems[s.Exec.System]
		for _, phase := range [][]ast.Exec{sys.Observations, sys.Actions} {
			for _, e := range phase {
				e.Node = ""
				e.Each = s.Exec.Each
				out = append(out, bodyStep{Line: e.Line, Exec: &e})
			}
		}
	}
	return out
}
