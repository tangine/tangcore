//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestDefTokErrKo — an unclosed delimiter in a 정의 entry is coded by the slot it opens
package ko

import (
	"errors"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestDefTokErrKo(t *testing.T) {
	tokErr := errAtKo("t.md", 1, diag.CodeSyntax, "unclosed")
	cases := map[string]string{
		"`x` 는 [\"a\" 을 뜻한다":        diag.CodeDefinitionValue,
		"`x` 는 `L` 을 \"a 파일에서 읽는다":  diag.CodeDefinitionValue,
		"`x` 는 \"a 을 뜻한다":           diag.CodeLiteral,
		"`x` 는 a`b 을 뜻한다":           diag.CodeLiteral,
		"`x 는 a 을 뜻한다":              diag.CodeSyntax,
		"`x` 는 `L 을 \"a\" 파일에서 읽는다": diag.CodeSyntax,
	}
	for in, want := range cases {
		if err := defTokErrKo(scan.Item{Text: in, No: 1}, tokErr, "t.md"); codeOfKo(err) != want {
			t.Errorf("defTokErrKo(%q) = %v, want %s", in, err, want)
		}
	}
	if err := defTokErrKo(scan.Item{Text: "`x 는 a 을 뜻한다", No: 1}, tokErr, "t.md"); !errors.Is(err, tokErr) {
		t.Errorf("a term name left open: got %v, want the tokenizer's error", err)
	}
}
