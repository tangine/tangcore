//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what writeEach — generate one scoped action body per contiguous loop
package gen

import (
	"fmt"
	"strings"
)

func writeEach(w *strings.Builder, subject, owner string, steps []bodyStep) []bodyStep {
	loop := steps[0].Exec.Each[0]
	var body []bodyStep
	for _, s := range steps {
		if s.Exec == nil || len(s.Exec.Each) == 0 || s.Exec.Each[0] != loop {
			break
		}
		e := *s.Exec
		e.Each = e.Each[1:]
		s.Exec = &e
		body = append(body, s)
	}
	fmt.Fprintf(w, "if err := tangdown.Each(ctx, %q, %q, func(ctx tangine.Context) error {\n", loop.List, loop.Item)
	writeDoBody(w, subject, owner, body)
	fmt.Fprintln(w, "}); err != nil { return err }")
	return steps[len(body):]
}
