//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestErrorLineKo — line of a positioned error, wrapped or not; 0 otherwise
package ko

import (
	"errors"
	"fmt"
	"testing"
)

func TestErrorLineKo(t *testing.T) {
	pe := errAtKo("t.md", 7, "TGP-000", "x")
	cases := []struct {
		err  error
		want int
	}{
		{pe, 7},
		{fmt.Errorf("wrap: %w", pe), 7},
		{errors.New("plain"), 0},
		{nil, 0},
	}
	for _, c := range cases {
		if got := errorLineKo(c.err); got != c.want {
			t.Errorf("errorLineKo(%v) = %d, want %d", c.err, got, c.want)
		}
	}
}
