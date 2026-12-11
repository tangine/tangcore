//ff:func feature=custom type=test control=iteration dimension=1
//ff:what stringLit — raw·interpreted 문자열 리터럴은 값, 이름·숫자 리터럴·연결은 아님
package custom

import "testing"

func TestStringLit(t *testing.T) {
	cases := []struct {
		src, want string
		ok        bool
	}{
		{`"a\nb"`, "a\nb", true},
		{"`in:\n  x: int`", "in:\n  x: int", true},
		{"name", "", false},
		{"1", "", false},
		{`"a" + "b"`, "", false},
	}
	for _, c := range cases {
		if got, ok := stringLit(mustExpr(t, c.src)); got != c.want || ok != c.ok {
			t.Errorf("%s: %q %v", c.src, got, ok)
		}
	}
}
