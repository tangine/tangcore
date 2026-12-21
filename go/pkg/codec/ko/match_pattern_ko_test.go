//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestMatchPatternKo — pattern notation: kinds, particle pairs, optional/repeat, groups, captures
package ko

import (
	"testing"
)

func TestMatchPatternKo(t *testing.T) {
	cases := []struct {
		pat, in string
		ok      bool
		caps    string
	}{
		{"N:a 은/는? N:p 에서? 참조한다", "`p` 는 `x/y` 에서 참조한다", true, "a=`p` p=`x/y`"},
		{"N:a 은/는? N:p 에서? 참조한다", "`p` `x/y` 참조한다", true, "a=`p` p=`x/y`"},
		{"N:a 은/는? N:p 에서? 참조한다", "`x/y` 에서 `p` 를 참조한다", false, ""},
		{"(N:c (면/이면 | 이/가 아니면:neg))? 한_번만/한번만:once? R:f 한다", "`C` 가 아니면 한 번만 `a`.`f` 한다", true, "c=`C` f=`a`.`f` neg=아니면 once=한"},
		{"(N:c (면/이면 | 이/가 아니면:neg))? 한_번만/한번만:once? R:f 한다", "`C` 를 `F` 한다", false, ""},
		{"(N:c (면/이면 | 이/가 아니면:neg))? 한_번만/한번만:once? R:f 한다", "한 번 `F` 한다", false, ""},
		{"N:n ( > N:n )+ 순서로 배제한다", "`a` > `b` > `c` 순서로 배제한다", true, "n=`a` n=`b` n=`c`"},
		{"N:n ( > N:n )+ 순서로 배제한다", "`a` 순서로 배제한다", false, ""},
		{"N* W:w ,? D:d? P? S? L? C? B?", "`a` `b` x , 1 5% \"s\" [1] 맥락[\"k\"] {a: 1}", true, "d=1 w=x"},
		{"N:x R:y", "`a`.`b` `c`", false, ""},
		{"N:x", "", false, ""},
		{"한_번만", "한", false, ""},
	}
	for _, c := range cases {
		toks, _ := tokenizeKo(c.in)
		caps, ok := matchPatternKo(compilePatternKo(c.pat), toks)
		if ok != c.ok {
			t.Errorf("%q ~ %q: ok=%v, want %v", c.pat, c.in, ok, c.ok)
			continue
		}
		if got := capsTextKo(caps); ok && got != c.caps {
			t.Errorf("%q ~ %q: caps %s, want %s", c.pat, c.in, got, c.caps)
		}
	}
	for _, bad := range []string{"( N", "N )", "(N"} {
		if !panicsKo(func() { compilePatternKo(bad) }) {
			t.Errorf("compilePatternKo(%q) did not panic", bad)
		}
	}
}
