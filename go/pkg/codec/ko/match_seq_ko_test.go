//ff:func feature=tangdown type=parser control=sequence
//ff:what TestMatchSeqKo — an empty sequence calls its continuation; a sequence matches each node in order
package ko

import (
	"testing"
)

func TestMatchSeqKo(t *testing.T) {
	toks, _ := tokenizeKo("`a` 이다")
	end := func(j int, _ []capKo) bool { return j == len(toks) }
	if matchSeqKo(nil, toks, 0, nil, end) {
		t.Error("matchSeqKo(empty) consumed nothing yet reached the end")
	}
	if !matchSeqKo(nil, toks, 2, nil, end) {
		t.Error("matchSeqKo(empty) at the end did not call its continuation")
	}
	subs := []*patKo{parsePatElemKo("N"), parsePatElemKo("이다")}
	if !matchSeqKo(subs, toks, 0, nil, end) {
		t.Error("matchSeqKo(N 이다) did not match `a` 이다")
	}
	if matchSeqKo(subs[1:], toks, 0, nil, end) {
		t.Error("matchSeqKo(이다) matched `a` 이다")
	}
}
