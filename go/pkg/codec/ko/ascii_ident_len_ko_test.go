//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestAsciiIdentLenKo — leading ASCII identifier run length
package ko

import (
	"testing"
)

func TestAsciiIdentLenKo(t *testing.T) {
	cases := map[string]int{"": 0, "버튼": 0, "onClick.x": 7, "a_B9 c": 4, "Zz": 2, ".x": 0}
	for in, want := range cases {
		if got := asciiIdentLenKo(in); got != want {
			t.Errorf("asciiIdentLenKo(%q) = %d, want %d", in, got, want)
		}
	}
}
