//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestFlattenErrorsKo — joined errors flattened recursively, nils dropped
package ko

import (
	"errors"
	"testing"
)

func TestFlattenErrorsKo(t *testing.T) {
	a, b, c := errors.New("a"), errors.New("b"), errors.New("c")
	got := flattenErrorsKo([]error{nil, a, errors.Join(b, errors.Join(nil, c)), nil})
	want := []error{a, b, c}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("got[%d] = %v, want %v", i, got[i], want[i])
		}
	}
	if flattenErrorsKo(nil) != nil {
		t.Error("nil input must flatten to nil")
	}
}
