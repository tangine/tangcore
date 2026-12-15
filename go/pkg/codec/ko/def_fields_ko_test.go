//ff:func feature=tango type=parser control=sequence
//ff:what TestDefFieldsKo — non-struck field children parse in order; a bad field is an error
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestDefFieldsKo(t *testing.T) {
	items := []scan.Item{
		{Text: "`a` 를 가진다, 타입 string", No: 2},
		{Text: "`old` 를 가진다, 타입 string", No: 3, Struck: true},
		{Text: "`b` 를 가진다, 타입 `p`.`T`", No: 4},
	}
	fields, err := defFieldsKo(items, "t.md")
	if err != nil || len(fields) != 2 || fields[0].Name != "a" || fields[1].Type != "p.T" {
		t.Errorf("defFieldsKo = %+v, %v; want fields a and b (p.T)", fields, err)
	}
	if _, err := defFieldsKo([]scan.Item{{Text: "아무 말", No: 2}}, "t.md"); codeOfKo(err) != diag.CodeUnknownStatement {
		t.Errorf("defFieldsKo(bad) err = %v, want %s", err, diag.CodeUnknownStatement)
	}
}
