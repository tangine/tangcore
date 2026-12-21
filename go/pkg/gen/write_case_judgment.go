//ff:func feature=tangdown type=codegen control=sequence
//ff:what writeCaseJudgment — judges a condition case once per do func, returning its verdict variable
package gen

import (
	"fmt"
	"strings"
)

// writeCaseJudgment returns the verdict variable of condition case caseName
// (of the TANGDOWN package See alias names, when alias is set) in the do func
// being written: "" for an unconditional do (caseName ""), the recorded
// variable when the case was already judged earlier in the body, otherwise it
// writes the judgment, records the variable in verdicts and returns it. A
// same-package case is judged by tangdownCaseVerdict on its case graph, an
// Evaluate error returned at once; a case of another TANGDOWN package by that
// package's exported "alias.Checking<Case>" rule func (renderCheckingWrapper),
// whose Evaluate error panics; its variable "<alias>_<Case>Verdict" carries an
// underscore no same-package case variable has. So a case is judged once per execution, at its
// first reference.
func writeCaseJudgment(w *strings.Builder, verdicts map[string]string, alias, caseName string) string {
	if caseName == "" {
		return ""
	}
	key := alias + "." + caseName
	if v, ok := verdicts[key]; ok {
		return v
	}
	if alias != "" {
		v := goIdent(alias) + "_" + goIdentExported(caseName) + "Verdict"
		fmt.Fprintf(w, "\t%s, _ := %s.Checking%s(ctx, nil)\n", v, goImportName(alias), goIdentExported(caseName))
		verdicts[key] = v
		return v
	}
	ident := goIdent(caseName)
	v := ident + "Verdict"
	fmt.Fprintf(w, "\t%s, _, err := tangdownCaseVerdict(%sGraph, ctx)\n", v, ident)
	fmt.Fprintln(w, "\tif err != nil {")
	fmt.Fprintln(w, "\t\treturn err")
	fmt.Fprintln(w, "\t}")
	verdicts[key] = v
	return v
}
