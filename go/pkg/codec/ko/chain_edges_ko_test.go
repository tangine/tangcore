//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestChainEdgesKo — a chain of three names desugars into its three earlier→later edges, the first keeping the chain, each with its own name spans
package ko

import (
	"fmt"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

// TestChainEdgesKo desugars `가` > `나나` > `C` (text at column 6 of line 7):
// three edges at the statement's position, each with the byte spans of its
// own two names — `가` 6–11, `나나` 14–22, `C` 25–28 (Hangul is 3 bytes).
func TestChainEdgesKo(t *testing.T) {
	it := scan.Item{No: 7, Col: 6, Text: "`가` > `나나` > `C` 순서로 배제한다"}
	toks, _ := tokenizeKo(it.Text)
	var names []tokKo
	for _, tk := range toks {
		if tk.Kind == tkNameKo {
			names = append(names, tk)
		}
	}
	got := ""
	for _, e := range chainEdgesKo(names, it) {
		got += fmt.Sprintf("%s>%s@%d:%d-%d %d-%d,%d-%d%v ", e.Superseder, e.Superseded, e.Line, e.Col, e.EndCol,
			e.SupersederSpan.Col, e.SupersederSpan.EndCol, e.SupersededSpan.Col, e.SupersededSpan.EndCol, e.Chain)
	}
	end := 6 + len(it.Text)
	want := fmt.Sprintf("가>나나@7:6-%d 6-11,14-22[가 나나 C] 가>C@7:6-%[1]d 6-11,25-28[] 나나>C@7:6-%[1]d 14-22,25-28[] ", end)
	if got != want {
		t.Errorf("chainEdgesKo = %q, want %q", got, want)
	}
}
