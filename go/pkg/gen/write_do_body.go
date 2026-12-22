//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what writeDoBody — writes a do func's body: each step in written order, each case judged once at its first reference
package gen

import (
	"fmt"
	"strings"
)

// writeDoBody writes the statements of a do func
// func(ctx tangine.Context, backing tangine.Backing) error for a provides or
// internal body: each step in written order — an is-required declaration as a
// tangdown.Required check at its position, a do statement as a gated call
// (writeDoStep). A condition case is judged once, at its first reference
// (writeCaseJudgment), and its verdict variable is reused by every later do
// naming it — even when a do in between changed ctx (which clears the tangine
// engine's rule memo), the case is not judged again in this execution. owner
// is the once-key owner (onceKey); the body ends in "return nil".
func writeDoBody(w *strings.Builder, subject, owner string, steps []bodyStep) {
	verdicts := make(map[string]string)
	for len(steps) > 0 {
		s := steps[0]
		if s.Exec != nil && len(s.Exec.Each) > 0 {
			steps = writeEach(w, subject, owner, steps)
			continue
		}
		steps = steps[1:]
		if s.Require != nil {
			writeRequiredGuard(w, []string{s.Require.Field}, false)
			continue
		}
		if a := s.Exec.SystemAlias; a != "" {
			fmt.Fprintf(w, "if err:=%s.System%s(ctx);err!=nil{return err}\n", goImportName(a), goIdentExported(s.Exec.System))
			continue
		}
		if s.Exec.System != "" {
			fmt.Fprintf(w, "if err:=tangdownSystem_%s_%s(ctx);err!=nil{return err}\n", goIdent(subject), goIdent(s.Exec.System))
			continue
		}
		v := writeCaseJudgment(w, verdicts, s.Exec.NodeAlias, s.Exec.Node)
		writeDoStep(w, *s.Exec, v, onceKey(subject, owner, s.DoIdx))
	}
	fmt.Fprintln(w, "\treturn nil")
}
