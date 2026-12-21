//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestEventTextKo — qualified event forms (backtick names, ASCII identifiers, dotted) and rejects
package ko

import (
	"testing"
)

func TestEventTextKo(t *testing.T) {
	cases := []struct {
		in, want string
		ok       bool
	}{
		{"`버튼 눌림` 이", "`버튼 눌림`", true},
		{"`결제`.`완료` 가", "`결제`.`완료`", true},
		{"order.paid", "order.paid", true},
		{"`a`.b", "`a`.b", true},
		{"order.", "", false},
		{"버튼 눌림", "", false},
		{"`a` b", "", false},
		{"", "", false},
		{"a..b", "", false},
	}
	for _, c := range cases {
		got, ok := eventTextKo(c.in)
		if ok != c.ok || (ok && got != c.want) {
			t.Errorf("eventTextKo(%q) = %q, %v; want %q, %v", c.in, got, ok, c.want, c.ok)
		}
	}
}
