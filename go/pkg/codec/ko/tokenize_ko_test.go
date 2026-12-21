//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestTokenizeKo — delimiter units, attached particles, numbers, percents, and unclosed delimiters
package ko

import (
	"fmt"
	"strings"
	"testing"
)

func TestTokenizeKo(t *testing.T) {
	show := func(toks []tokKo) string {
		var b []string
		for _, t := range toks {
			b = append(b, fmt.Sprintf("%d:%s", t.Kind, t.Text))
		}
		return strings.Join(b, " ")
	}
	cases := []struct{ in, want string }{
		{"`C` 면 한 번만 {a: \"}\", b: [1]}로 `m`.`Sum` 해서 {t: 맥락[\"t\"]}에 쓴다",
			"1:`C` 0:면 0:한 0:번만 2:{a: \"}\", b: [1]} 0:로 1:`m`.`Sum` 0:해서 2:{t: 맥락[\"t\"]} 0:에 0:쓴다"},
		{"\"VIP\"와 650과 0.5의 VIP와 서울과 `x`과 -1.5e3",
			"5:\"VIP\" 0:와 6:650 0:과 6:0.5 0:의 0:VIP 0:와 0:서울과 1:`x` 0:과 6:-1.5e3"},
		{"확신 75% 이상이면, 맥락[\"a\"][\"b\"] [\"x\", \"]\"] 7:00 `a`.`b`.`c` `a`.b",
			"0:확신 7:75 0:이상이면 8:, 4:맥락[\"a\"][\"b\"] 3:[\"x\", \"]\"] 0:7:00 1:`a`.`b`.`c` 1:`a` 0:.b"},
		{"\t- 맥락 %", "0:- 0:맥락 0:%"},
		{`"a\"b" x`, `5:"a\"b" 0:x`},
	}
	for _, c := range cases {
		toks, ok := tokenizeKo(c.in)
		if got := show(toks); !ok || got != c.want {
			t.Errorf("tokenizeKo(%q)\n got %s (ok=%v)\nwant %s", c.in, got, ok, c.want)
		}
	}
	for _, bad := range []string{"`a", "{a: 1", "[1", "\"x", "맥락[\"a\"", "맥락[\"a\"][", "{a: \"}", "`a`.`b"} {
		if _, ok := tokenizeKo(bad); ok {
			t.Errorf("tokenizeKo(%q) ok, want unclosed", bad)
		}
	}
	if toks, _ := tokenizeKo("`a`.`b`"); len(toks[0].Parts) != 2 || toks[0].Parts[1] != "b" {
		t.Errorf("parts = %v", toks[0].Parts)
	}
}
