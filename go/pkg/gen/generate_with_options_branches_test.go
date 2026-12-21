//ff:func feature=tangdown type=codegen control=sequence
//ff:what TestGenerateWithOptionsBranches — rule, case, provides legacy run/check and internal-interval errors abort; a case pulls in the case helper
package gen

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestGenerateWithOptionsBranches(t *testing.T) {
	ruleErr := &ast.Document{Package: "p", Subject: "t", Rules: []ast.InlineRule{{Name: "bad"}}}
	if out, err := GenerateWithOptions(ruleErr, GenerateOptions{}); err == nil || out != "" {
		t.Fatalf("rule error: out=%q err=%v", out, err)
	}

	caseErr := &ast.Document{Package: "p", Subject: "t", Cases: []ast.Case{{
		Name:  "bad case",
		Nodes: []ast.Node{{Name: "n1", Role: ast.GeneralRule}},
		Execs: []ast.Exec{{Kind: ast.RunExec, Case: "a", Node: "n1"}, {Kind: ast.RunExec, Case: "b", Node: "n1"}},
	}}}
	if out, err := GenerateWithOptions(caseErr, GenerateOptions{}); err == nil || out != "" {
		t.Fatalf("case error: out=%q err=%v", out, err)
	}

	providesErr := &ast.Document{Package: "p", Subject: "t", Provides: []ast.Endpoint{{Name: "pay", Runs: []string{"c"}, Line: 4}}}
	if out, err := GenerateWithOptions(providesErr, GenerateOptions{}); err == nil || out != "" || !strings.Contains(err.Error(), `provides "pay" line 4: run/check statements are not generated`) {
		t.Fatalf("provides legacy error: out=%q err=%v", out, err)
	}

	intervalErr := &ast.Document{Package: "p", Subject: "t", Internals: []ast.Internal{{Kind: ast.EveryTick, Interval: "7:00", Line: 9}}}
	if out, err := GenerateWithOptions(intervalErr, GenerateOptions{}); err == nil || out != "" || !strings.Contains(err.Error(), "time-of-day schedules are not supported by gen") {
		t.Fatalf("interval error: out=%q err=%v", out, err)
	}

	ok := &ast.Document{Package: "p", Subject: "t", Cases: []ast.Case{{Name: "gate", Nodes: []ast.Node{{Name: "n1", Role: ast.GeneralRule}}}}}
	out, err := GenerateWithOptions(ok, GenerateOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "func newGateGraph() *tangine.Graph") {
		t.Fatalf("case graph builder missing:\n%s", out)
	}
	var helper strings.Builder
	writeCaseHelper(&helper, false)
	if first := strings.SplitN(strings.TrimSpace(helper.String()), "\n", 2)[0]; !strings.Contains(out, first) {
		t.Fatalf("case helper %q missing from output", first)
	}
}
