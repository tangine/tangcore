//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestKoCodecEncode — valid document tiles with locale ko; structure errors stop; required sections checked last
package ko

import (
	"strings"
	"testing"
)

func TestKoCodecEncode(t *testing.T) {
	ok := "## tango:주제\n- 이 문서는 `p` 의 `t` 이다\n\n## tango:사안\n- `c` 의 경우에\n  1. `x` 은 필수다\n"
	d, err := KoCodec{}.Encode([]byte(ok), "t.md")
	if err != nil || d.Locale != "ko" || d.AST.Subject != "t" || len(d.AST.Cases) != 1 {
		t.Fatalf("valid: d=%+v err=%v", d, err)
	}
	cases := []struct{ src, want string }{
		{"##tango:주제\n## tango:모름\n", "t.md:1: malformed tango section header \"##tango:주제\": expected `## tango:<이름>`\nt.md:2: unknown tango section: \"모름\""},
		{"## tango:주제\n* x\n## tango:사안\n## tango:사안\n", "t.md:4: duplicate tango:사안 section (first declared at line 3)"},
		{"## tango:주제\n- 이 문서는 `p` 의 `t` 이다\n", "t.md:1: at least one of tango:사안, tango:업무, tango:내부 sections is required"},
		{"## tango:주제\n* x\n", "t.md:1: tango:주제 requires '이 문서는 `패키지` 의 `이름` 이다'\nt.md:2: unreadable line in tango section"},
	}
	for _, c := range cases {
		_, err := KoCodec{}.Encode([]byte(c.src), "t.md")
		if err == nil || !strings.HasPrefix(err.Error(), c.want) {
			t.Errorf("Encode(%q) error = %v, want prefix %q", c.src, err, c.want)
		}
	}
}
