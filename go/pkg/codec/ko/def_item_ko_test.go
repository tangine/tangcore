//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestDefItemKo — 정의 entries by pattern: file, struct, list, constant, tails, and coded errors
package ko

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestDefItemKo(t *testing.T) {
	fields := []scan.Item{{Text: "`a` 를 가진다, 타입 Currency", No: 2}, {Text: "`b` 을 가진다 타입 `p`.`T`", No: 3}, {Text: "`c` 를 가진다, 타입 Text", No: 4, Struck: true}}
	ok := []struct {
		it   scan.Item
		want string
	}{
		{scan.Item{Text: "`x` 는 `JSON 목록` 을 \"./x.json\" 파일에서 읽는다"}, `"kind":3,"loadType":"JSON 목록","filePath":"./x.json"`},
		{scan.Item{Text: "`x` 는 다음을 뜻한다", Children: fields}, `"fields":[{"name":"a","type":"Currency","line":2},{"name":"b","type":"p.T","line":3}]`},
		{scan.Item{Text: "`x` 는 다음 을 뜻한다", Children: fields[:1]}, `"fields":[{"name":"a"`},
		{scan.Item{Text: "`x` 는 [\"뜻한다\", \"b\"]을 뜻한다"}, `"strings":["뜻한다","b"]`},
		{scan.Item{Text: "`x` 는 \"뜻한다\" 을 뜻한다, 타입 `c`.`T`"}, `"value":"뜻한다","specRef":{"alias":"c","name":"T"}`},
		{scan.Item{Text: "`x` 는 650을 뜻한다 타입 `T`"}, `"value":"650","specRef":{"name":"T"}`},
		{scan.Item{Text: "`x` 는 마을을 뜻한다"}, `"value":"마을"`},
	}
	for _, c := range ok {
		def, err := defItemKo(c.it, "t.md")
		zeroPosKo(&def)
		js, _ := json.Marshal(def)
		if err != nil || !strings.Contains(string(js), c.want) {
			t.Errorf("%q: %s err=%v, want %s", c.it.Text, js, err, c.want)
		}
	}
	bad := []struct {
		it   scan.Item
		code string
	}{
		{scan.Item{Text: "`x` 는 다음을 뜻한다, 타입 `a`.`T`", Children: fields}, diag.CodeTrailingText},
		{scan.Item{Text: "`x` 는 다음을 뜻한다 그리고 뭔가", Children: fields}, diag.CodeTrailingText},
		{scan.Item{Text: "`x` 는 650 을 뜻한다 그리고 뭔가"}, diag.CodeTrailingText},
		{scan.Item{Text: "`x` 는 [\"a\"] 을 뜻한다, 타입 `T`"}, diag.CodeDefinitionValue},
		{scan.Item{Text: "`x` 는 다음을 뜻한다", Children: []scan.Item{{Text: "`a` 는 필수다"}}}, diag.CodeUnknownStatement},
		{scan.Item{Text: "`x` 는 다음을 뜻한다", Children: []scan.Item{{Text: "`a` 를 가진다"}}}, diag.CodeSyntax},
		{scan.Item{Text: "`x` 는 다음을 뜻한다", Children: []scan.Item{{Text: "`a 를 가진다"}}}, diag.CodeSyntax},
		{scan.Item{Text: "`x` 는 VIP 만 을 뜻한다"}, diag.CodeLiteral},
		{scan.Item{Text: "x 는 1 을 뜻한다"}, diag.CodeSyntax},
		{scan.Item{Text: "`x` 는 1 을 말한다"}, diag.CodeUnknownStatement},
		{scan.Item{Text: "`x` 는 \"1 을 뜻한다"}, diag.CodeLiteral},
		{scan.Item{Text: "`x 는 \"a\" 파일에서 읽는다"}, diag.CodeSyntax},
		{scan.Item{Text: "`x` 는 \"a\" 파일에서 읽는다"}, diag.CodeSyntax},
		{scan.Item{Text: "`x` 는 `l` 을 파일에서 읽는다"}, diag.CodeDefinitionValue},
		{scan.Item{Text: "`x` 는 `l` 을 \"\" 파일에서 읽는다"}, diag.CodeDefinitionValue},
		{scan.Item{Text: "`x` 는 `l` 을 \"a\" 파일에서 읽는다", Children: fields}, diag.CodeNoNestedItems},
	}
	for _, c := range bad {
		if _, err := defItemKo(c.it, "t.md"); codeOfKo(err) != c.code {
			t.Errorf("%q: err = %v, want %s", c.it.Text, err, c.code)
		}
	}
}
