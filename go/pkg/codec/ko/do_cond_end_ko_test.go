//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestDoCondEndKo — the condition ends at the first 한 번만, argument brace, or ref backtick
package ko

import "testing"

// TestDoCondEndKo checks that doCondEndKo picks the earliest of 한 번만/한번만,
// '{', and '`', and returns -1 when none occurs.
func TestDoCondEndKo(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{" 면 `F`", len(" 면 ")},
		{" 면 한 번만 {a: 1} 로 `F`", len(" 면 ")},
		{" 면 한번만 `F`", len(" 면 ")},
		{" 면 {a: 1} 로 `F`", len(" 면 ")},
		{" 면", -1},
	}
	for _, c := range cases {
		if got := doCondEndKo(c.in); got != c.want {
			t.Errorf("%q = %d, want %d", c.in, got, c.want)
		}
	}
}
