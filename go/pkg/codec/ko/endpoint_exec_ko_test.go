//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestEndpointExecKo — do appended, parse error, unrecognized statement, and 진행한다·되돌린다 rejected
package ko

import (
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

// TestEndpointExecKo checks each outcome of endpointExecKo: a do statement is
// appended to ep.Execs, and a malformed do, an unrecognized statement, and a
// 되돌린다 statement are errors that append nothing.
func TestEndpointExecKo(t *testing.T) {
	ep := &ast.Endpoint{Name: "e"}
	if err := endpointExecKo(ep, scan.Item{Text: "`c` 가 아니면 {code: 403} 로 `error`.`response` 한다", No: 1}, "t.md"); err != nil {
		t.Fatalf("do: %v", err)
	}
	if len(ep.Execs) != 1 || ep.Execs[0].Kind != ast.DoExec || ep.Execs[0].Node != "c" || !ep.Execs[0].Unless {
		t.Fatalf("Execs = %+v", ep.Execs)
	}
	cases := []struct {
		text, want string
	}{
		{"`c` 그리고 `f` 한다", "t.md:2: expected a do statement"},
		{"알 수 없는 문장", `t.md:2: 업무 "e": 알 수 없는 문장: "알 수 없는 문장"`},
		{"`c` 면 `f` 로 되돌린다", `t.md:2: 업무 "e": 되돌린다는 본문에서 받지 않는다`},
		{"`c` 진행한다", `t.md:2: 업무 "e": 진행한다·판정한다는 본문에서 받지 않는다`},
	}
	for _, c := range cases {
		err := endpointExecKo(ep, scan.Item{Text: c.text, No: 2}, "t.md")
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q: err = %v, want %q", c.text, err, c.want)
		}
	}
	if len(ep.Execs) != 1 {
		t.Errorf("Execs = %d after errors, want 1", len(ep.Execs))
	}
}
