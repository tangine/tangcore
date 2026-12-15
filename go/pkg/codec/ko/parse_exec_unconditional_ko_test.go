//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestParseExecUnconditionalKo — a do statement without a condition clause (한다/쓴다, 한 번만, qualified ref) is an unconditional do
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

// TestParseExecUnconditionalKo dispatches the unconditional do forms through
// parseExecKo: the result is a DoExec with an empty Node and no negation.
func TestParseExecUnconditionalKo(t *testing.T) {
	cases := []struct {
		text        string
		alias, name string
		once, out   bool
	}{
		{"`F` 한다", "", "F", false, false},
		{"`a`.`f` 한다", "a", "f", false, false},
		{"한 번만 `a`.`f` 한다", "a", "f", true, false},
		{"{id: 맥락[\"me\"][\"sid\"]} 로 `Session`.`FindByID` 해서 {sess: 맥락[\"sess\"]} 에 쓴다", "Session", "FindByID", false, true},
		{"`F` 해서 {token: 맥락[\"mt\"], hash: 맥락[\"mt-hash\"]} 에 쓴다", "", "F", false, true},
	}
	for _, c := range cases {
		ex, ok, err := parseExecKo(scan.Item{Text: c.text, No: 2}, "t.md")
		if err != nil || !ok {
			t.Errorf("%q: ok=%v err=%v", c.text, ok, err)
			continue
		}
		if ex.Kind != ast.DoExec || ex.Node != "" || ex.Unless || ex.Once != c.once || ex.Func.Alias != c.alias || ex.Func.Name != c.name || (len(ex.Outputs) > 0) != c.out {
			t.Errorf("%q: got %+v", c.text, ex)
		}
	}
}
