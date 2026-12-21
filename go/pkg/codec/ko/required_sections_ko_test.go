//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestRequiredSectionsKo — missing 주제, none of 사안/업무/내부 at line 1, 사안 without a case at its header, case-less 업무/내부 accepted
package ko

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/codec/scan"
)

func TestRequiredSectionsKo(t *testing.T) {
	subj := scan.Section{Name: "주제", HeaderNo: 1}
	cases := scan.Section{Name: "사안", HeaderNo: 6}
	provides := scan.Section{Name: "업무", HeaderNo: 9}
	internal := scan.Section{Name: "내부", HeaderNo: 12}
	withCase := &ast.Document{Cases: []ast.Case{{Name: "c"}}}
	tests := []struct {
		name string
		a    *ast.Document
		secs []scan.Section
		want string
	}{
		{"ok", withCase, []scan.Section{subj, cases}, ""},
		{"provides only", &ast.Document{}, []scan.Section{subj, provides}, ""},
		{"internal only", &ast.Document{}, []scan.Section{subj, internal}, ""},
		{"no subject", withCase, []scan.Section{cases}, "t.md:1: tangdown:주제 section is required"},
		{"none of 사안/업무/내부", withCase, []scan.Section{subj}, "t.md:1: at least one of tangdown:사안, tangdown:업무, tangdown:내부 sections is required"},
		{"empty cases", &ast.Document{}, []scan.Section{subj, cases, provides}, "t.md:6: tangdown:사안 requires at least one '`이름` 의 경우에' or '`이름` 의 경우를 정하라' item"},
	}
	for _, c := range tests {
		err := requiredSectionsKo(c.a, c.secs, "t.md")
		got := ""
		if err != nil {
			got = err.Error()
		}
		if got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}
