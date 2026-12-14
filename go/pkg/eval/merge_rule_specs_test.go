//ff:func feature=tango type=engine control=sequence
//ff:what TestMergeRuleSpecsRejectsConflict — equal same-name Backing merge, new names append, different same-name Backing conflict
package eval

import (
	"testing"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func TestMergeRuleSpecsRejectsConflict(t *testing.T) {
	_, err := mergeRuleSpecs(toulmin.Backing{&derivedSpec{name: "x"}}, toulmin.Backing{&derivedSpec{name: "x"}})
	if err != nil {
		t.Fatalf("equal backing conflict: %v", err)
	}
	merged, err := mergeRuleSpecs(toulmin.Backing{&derivedSpec{name: "x"}}, toulmin.Backing{&testSpec{Name: "y"}})
	if err != nil || len(merged) != 2 || merged[1].SpecName() != "y" {
		t.Fatalf("new supplied spec must be appended: %v %v", merged, err)
	}
	_, err = mergeRuleSpecs(toulmin.Backing{&derivedSpec{name: "x"}}, toulmin.Backing{&testSpec{Name: "x"}})
	if err == nil {
		t.Fatal("different backing with the same SpecName must conflict")
	}
}
