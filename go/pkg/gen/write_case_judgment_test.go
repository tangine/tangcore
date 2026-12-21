//ff:func feature=tangdown type=codegen control=sequence
//ff:what TestWriteCaseJudgment — unconditional writes nothing; the first reference judges, a later one reuses the verdict variable; an alias case calls alias.Checking<Case>
package gen

import (
	"strings"
	"testing"
)

func TestWriteCaseJudgment(t *testing.T) {
	var w strings.Builder
	verdicts := map[string]string{}
	if v := writeCaseJudgment(&w, verdicts, "", ""); v != "" || w.Len() != 0 {
		t.Fatalf("unconditional: v=%q out=%q", v, w.String())
	}
	if v := writeCaseJudgment(&w, verdicts, "", "can pay"); v != "canPayVerdict" {
		t.Fatalf("first reference: v=%q", v)
	}
	want := "\tcanPayVerdict, _, err := tangdownCaseVerdict(canPayGraph, ctx)\n\tif err != nil {\n\t\treturn err\n\t}\n"
	if w.String() != want {
		t.Fatalf("got %q, want %q", w.String(), want)
	}
	if v := writeCaseJudgment(&w, verdicts, "", "can pay"); v != "canPayVerdict" || w.String() != want {
		t.Fatalf("reuse: v=%q out=%q", v, w.String())
	}
	var x strings.Builder
	if v := writeCaseJudgment(&x, verdicts, "adm", "can pay"); v != "adm_CanPayVerdict" {
		t.Fatalf("alias case: v=%q", v)
	}
	wantX := "\tadm_CanPayVerdict, _ := adm.CheckingCanPay(ctx, nil)\n"
	if v := writeCaseJudgment(&x, verdicts, "adm", "can pay"); v != "adm_CanPayVerdict" || x.String() != wantX {
		t.Fatalf("alias reuse: v=%q out=%q", v, x.String())
	}
}
