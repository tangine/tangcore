//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestFormMissKo — a miss without the form's final keyword is TGP-013, with it TGP-014
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestFormMissKo(t *testing.T) {
	cases := map[string]string{
		"`a` 는 그냥 참조":   diag.CodeUnknownStatement,
		"`a` 는 그냥 참조한다": diag.CodeSyntax,
	}
	for in, want := range cases {
		toks, _ := tokenizeKo(in)
		if err := formMissKo(toks, "참조한다", "`별칭` 은 `경로` 에서 참조한다", 1, "t.md"); codeOfKo(err) != want {
			t.Errorf("formMissKo(%q) = %v, want %s", in, err, want)
		}
	}
}
