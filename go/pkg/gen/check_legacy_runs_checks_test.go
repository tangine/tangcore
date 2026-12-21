//ff:func feature=tangdown type=codegen control=sequence
//ff:what TestCheckLegacyRunsChecks — no legacy lists pass; runs or checks are refused naming the owner and line
package gen

import "testing"

func TestCheckLegacyRunsChecks(t *testing.T) {
	if err := checkLegacyRunsChecks(`provides "p"`, 3, nil, nil); err != nil {
		t.Fatalf("empty lists rejected: %v", err)
	}
	want := `gen: provides "p" line 3: run/check statements are not generated (name the case in a do statement's condition)`
	if err := checkLegacyRunsChecks(`provides "p"`, 3, []string{"c"}, nil); err == nil || err.Error() != want {
		t.Errorf("runs: %v", err)
	}
	if err := checkLegacyRunsChecks(`provides "p"`, 3, nil, []string{"c"}); err == nil || err.Error() != want {
		t.Errorf("checks: %v", err)
	}
}
