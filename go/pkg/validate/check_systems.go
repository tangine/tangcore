//ff:func feature=tangdown type=validator control=iteration dimension=2
//ff:what checkSystems — validate unique participants and document-local system calls
package validate

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
	"slices"
)

func checkSystems(doc *ast.Document, pkgCases map[string]bool) []error {
	var errs []error
	declared := map[string]bool{}
	cases := knownCases(doc, pkgCases)
	for _, s := range doc.Systems {
		at := ast.Span{Line: s.Line}
		if p := nameFormProblem(s.Name); p != "" {
			errs = append(errs, errAt(doc.Path, at, diag.CodeNameProblem, "system %q %s", s.Name, p))
		}
		if declared[s.Name] {
			errs = append(errs, errAt(doc.Path, at, diag.CodeDuplicateName, "duplicate system %q", s.Name))
		}
		declared[s.Name] = true
		if s.MaxTicks <= 0 || len(s.Cases) == 0 || len(s.Stops) == 0 {
			errs = append(errs, errAt(doc.Path, at, diag.CodeMissingCase, "system %q needs a positive tick limit, judgment and stop case", s.Name))
		}
		seen := map[string]bool{}
		for _, name := range slices.Concat(s.Cases, s.Stops) {
			if seen[name] {
				errs = append(errs, errAt(doc.Path, at, diag.CodeDuplicateName, "system %q repeats case %q", s.Name, name))
			}
			seen[name] = true
			if !cases[name] {
				errs = append(errs, errAt(doc.Path, at, diag.CodeMissingCase, "system %q references missing case %q", s.Name, name))
			}
		}
		for _, e := range slices.Concat(s.Observations, s.Actions) {
			if e.System != "" || len(e.Each) > 0 || e.NodeAlias != "" || (e.Node != "" && !slices.Contains(s.Cases, e.Node)) {
				errs = append(errs, errAt(doc.Path, execAt(e), diag.CodeDoCondition, "system %q: expected a do statement gated only by a participant case", s.Name))
			}
		}
	}
	for _, o := range bodyExecs(doc) {
		if alias := o.Exec.SystemAlias; alias != "" {
			if !aliasDeclared(seeAliasSet(doc), alias) {
				errs = append(errs, errAt(doc.Path, execAt(o.Exec), diag.CodeUndeclaredAlias, "unknown system alias %q", alias))
			}
			continue
		}
		if s := o.Exec.System; s != "" && !declared[s] {
			errs = append(errs, errAt(doc.Path, execAt(o.Exec), diag.CodeMissingCase, "unknown system %q", s))
		}
	}
	return errs
}
