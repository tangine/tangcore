//ff:func feature=tango type=parser control=sequence
//ff:what TestDefPosKo — defPosKo sets the statement position and the name span
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

// TestDefPosKo checks the fields defPosKo sets.
func TestDefPosKo(t *testing.T) {
	it := scan.Item{Text: "`n` 은 규칙이다", No: 2, Col: 3}
	d := defPosKo(ast.Definition{Name: "n"}, it, tokKo{Off: 0, End: 3})
	if d.Name != "n" || d.Line != 2 || d.Col != 3 || d.EndLine != 2 || d.EndCol != 3+len(it.Text) || d.NameSpan != spanKo(2, 3, 6) {
		t.Errorf("defPosKo = %+v", d)
	}
}
