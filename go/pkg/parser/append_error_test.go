//ff:func feature=tangdown type=parser control=sequence
//ff:what TestAppendError — nil skipped, errorList flattened, plain error appended
package parser

import (
	"errors"
	"testing"
)

func TestAppendError(t *testing.T) {
	a, b, c := errors.New("a"), errors.New("b"), errors.New("c")
	errs := appendError(nil, nil)
	errs = appendError(errs, a)
	errs = appendError(errs, &errorList{errs: []error{b, c}})
	if len(errs) != 3 || errs[0] != a || errs[1] != b || errs[2] != c {
		t.Fatalf("unexpected %v", errs)
	}
}
