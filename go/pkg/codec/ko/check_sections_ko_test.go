//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestCheckSectionsKo — unknown, duplicate (with first line), out-of-order, and valid KO section headers
package ko

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/codec/scan"
)

func TestCheckSectionsKo(t *testing.T) {
	sec := func(name string, no int) scan.Section { return scan.Section{Name: name, HeaderNo: no} }
	cases := []struct {
		name string
		secs []scan.Section
		want string
	}{
		{"valid", []scan.Section{sec("주제", 1), sec("정의", 4), sec("사안", 9)}, ""},
		{"empty", nil, ""},
		{"unknown", []scan.Section{sec("주제", 1), sec("모름", 5)}, `t.md:5: unknown tangdown section: "모름"`},
		{"duplicate", []scan.Section{sec("주제", 1), sec("사안", 3), sec("사안", 8)}, "t.md:8: duplicate tangdown:사안 section (first declared at line 3)"},
		{"out of order", []scan.Section{sec("사안", 2), sec("주제", 6)}, "t.md:6: tangdown:주제 appears out of order"},
	}
	for _, c := range cases {
		err := checkSectionsKo(c.secs, "t.md")
		got := ""
		if err != nil {
			got = err.Error()
		}
		if got != c.want || (c.want != "" && !strings.HasPrefix(got, "t.md:")) {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}
