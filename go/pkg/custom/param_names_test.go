//ff:func feature=custom type=test control=sequence
//ff:what paramNames — 이름을 순서대로, 매개변수가 없으면 nil
package custom

import (
	"slices"
	"testing"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func TestParamNames(t *testing.T) {
	if got := paramNames([]toulmin.Param{{Name: "b", Type: "int64"}, {Name: "a", Type: "string"}}); !slices.Equal(got, []string{"b", "a"}) {
		t.Errorf("names = %v", got)
	}
	if got := paramNames([]toulmin.Param{}); got != nil {
		t.Errorf("empty = %v", got)
	}
}
