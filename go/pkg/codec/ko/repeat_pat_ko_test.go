//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestRepeatPatKo — '?' and '*' wrap the node; '+' is the node followed by its '*'
package ko

import (
	"testing"
)

func TestRepeatPatKo(t *testing.T) {
	cases := map[byte]string{'?': "?", '*': "*", '+': "s"}
	for q, want := range cases {
		p := &patKo{Op: 'k', Kind: tkNameKo}
		r := repeatPatKo(p, q)
		if string(r.Op) != want || r.Subs[0] != p {
			t.Errorf("repeatPatKo(%c) = %c, want %s around the node", q, r.Op, want)
		}
	}
	plus := repeatPatKo(&patKo{Op: 'k'}, '+')
	if len(plus.Subs) != 2 || plus.Subs[1].Op != '*' || plus.Subs[1].Subs[0] != plus.Subs[0] {
		t.Errorf("repeatPatKo(+) = %+v, want p then p*", plus)
	}
}
