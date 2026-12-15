//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestParseDefinitionKoTail — a struct head with a tail is an error; 뜻한다 inside a quoted value is part of the value
package ko

import (
	"slices"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestParseDefinitionKoTail(t *testing.T) {
	field := []scan.Item{{Text: "`f` 를 가진다, 타입 Integer", No: 2}}
	for _, text := range []string{
		"`x` 는 다음을 뜻한다, 타입 `a`.`T`",
		"`x` 는 다음을 뜻한다 그리고 뭔가",
	} {
		_, err := parseDefinitionKo(scan.Item{Text: text, No: 1, Children: field}, "t.md")
		pe, isPos := err.(*posErrorKo)
		if !isPos || pe.Code != diag.CodeTrailingText {
			t.Errorf("%q: err = %v, want %s", text, err, diag.CodeTrailingText)
		}
	}
	def, err := parseDefinitionKo(scan.Item{Text: "`x` 는 \"뜻한다\" 을 뜻한다", No: 1}, "t.md")
	if err != nil || def.Kind != ast.ConstDef || def.Value != "뜻한다" {
		t.Errorf("quoted 뜻한다: %+v err=%v", def, err)
	}
	def, err = parseDefinitionKo(scan.Item{Text: "`x` 는 [\"뜻한다\", \"b\"] 을 뜻한다", No: 1}, "t.md")
	if err != nil || def.Kind != ast.StringListDef || !slices.Equal(def.Strings, []string{"뜻한다", "b"}) {
		t.Errorf("list with 뜻한다: %+v err=%v", def, err)
	}
}
