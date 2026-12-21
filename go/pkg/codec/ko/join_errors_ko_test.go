//ff:func feature=tangdown type=parser control=sequence
//ff:what TestJoinErrorsKo — flattened, line-sorted (stable), deduplicated, nil when empty
package ko

import (
	"errors"
	"testing"
)

func TestJoinErrorsKo(t *testing.T) {
	if joinErrorsKo(nil) != nil || joinErrorsKo([]error{nil, errors.Join(nil)}) != nil {
		t.Fatal("no errors must join to nil")
	}
	errs := []error{
		errAtKo("t.md", 9, "TGP-000", "c"),
		errors.Join(errAtKo("t.md", 2, "TGP-000", "a"), errAtKo("t.md", 9, "TGP-000", "c")),
		errAtKo("t.md", 2, "TGP-000", "b"),
	}
	want := "t.md:2: a\nt.md:2: b\nt.md:9: c"
	if got := joinErrorsKo(errs).Error(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
