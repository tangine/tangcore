//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestSeePathProblemKo — a KO See written as a Go import path gives TGP-026 naming the logical path; a logical path passes
package ko

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/codec/scan"
	"github.com/tangine/tangcore/go/pkg/diag"
)

func TestSeePathProblemKo(t *testing.T) {
	bad := []struct{ path, want string }{
		{"github.com/tangine/tangstd/go/pkg/errors", `write the logical path "tangstd/errors"`},
		{"github.com/tangine/tangcore/go/pkg/log", `write the logical path "tangdown/log"`},
		{"example.com/app/internal/pay", "relative to the project root, without the module path"},
	}
	for _, c := range bad {
		_, err := seeItemKo(scan.Item{Text: "`x` 는 `" + c.path + "` 에서 참조한다", No: 7}, "t.md")
		if err == nil {
			t.Fatalf("%s: expected TGP-026", c.path)
		}
		pe, ok := err.(*posErrorKo)
		if !ok || pe.Code != diag.CodeSeePath || pe.Line != 7 || !strings.Contains(pe.Msg, c.want) {
			t.Errorf("%s: got %v", c.path, err)
		}
	}
	see, err := seeItemKo(scan.Item{Text: "`x` 는 `tangstd/errors` 에서 참조한다", No: 7}, "t.md")
	if err != nil || see.Package != "tangstd/errors" {
		t.Fatalf("logical path: got %+v, %v", see, err)
	}
}
