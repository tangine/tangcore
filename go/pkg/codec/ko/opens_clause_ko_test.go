//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestOpensClauseKo — commas, names, blocks, lists, keywords and particles open a clause; other tokens do not
package ko

import "testing"

// TestOpensClauseKo covers every case of opensClauseKo.
func TestOpensClauseKo(t *testing.T) {
	cases := []struct {
		tok  tokKo
		want bool
	}{
		{tokKo{Kind: tkCommaKo}, true},
		{tokKo{Kind: tkNameKo}, true},
		{tokKo{Kind: tkBlockKo}, true},
		{tokKo{Kind: tkListKo}, true},
		{tokKo{Kind: tkWordKo, Text: "는"}, true},
		{tokKo{Kind: tkWordKo, Text: "없는말"}, false},
		{tokKo{Kind: tkNumberKo, Text: "1"}, false},
	}
	for _, c := range cases {
		if got := opensClauseKo([]tokKo{c.tok}); got != c.want {
			t.Errorf("opensClauseKo(%+v) = %v, want %v", c.tok, got, c.want)
		}
	}
}
