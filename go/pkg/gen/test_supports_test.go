//ff:func feature=tango type=codegen control=iteration dimension=1
//ff:what TestSupports — verify signed edges across locales and reject lossy binary encoding
package gen_test

import (
	"github.com/toulminhq/tangocore/go/pkg/codec/en"
	"github.com/toulminhq/tangocore/go/pkg/codec/ko"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/stream"
	"github.com/toulminhq/tangocore/go/pkg/validate"
	"strings"
	"testing"
)

func TestSupports(t *testing.T) {
	src := "## tango:주제\n- 이 문서는 `robot` 의 `motion` 이다\n\n## tango:사안\n- `supported` 의 경우에\n  1. `noise` 는 일반 규칙이다\n  2. `free` 는 일반 규칙이다\n  3. `obstacle` 은 일반 규칙이다\n  4. `free` 면 `noise` 를 지지한다\n  5. `obstacle` 이면 `noise` 를 0.5의 세기로 지지한다\n"
	kc, ec := ko.KoCodec{}, en.ENCodec{}
	d, err := kc.Encode([]byte(src), "motion.md")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := stream.WriteDoc(d); err == nil || !strings.Contains(err.Error(), "supports") {
		t.Fatal(err)
	}
	for _, c := range []string{"0.5의 세기로", "0.5 의 세기로"} {
		d, err = kc.Encode([]byte(strings.Replace(src, "0.5의 세기로", c, 1)), "motion.md")
		if err != nil {
			t.Fatal(err)
		}
		out, err := doc.Render(d, ec)
		if err != nil || strings.Count(string(out), " supports ") != 2 {
			t.Fatal(string(out), err)
		}
		d, err = ec.Encode(out, "motion.md")
		if err != nil {
			t.Fatal(err)
		}
		out, err = doc.Render(d, kc)
		if err != nil || strings.Count(string(out), "지지한다") != 2 || !strings.Contains(string(out), "0.5의 세기로 지지한다") {
			t.Fatal(string(out), err)
		}
	}
	for _, bad := range []string{strings.Replace(src, "0.5의", "1.1의", 1), strings.Replace(src, "`noise` 를", "`unknown` 를", 1), src + "  6. `noise` 면 `free` 를 지지한다\n"} {
		if d, err := kc.Encode([]byte(bad), "motion.md"); err == nil && validate.Validate(d.AST) == nil {
			t.Fatal(bad)
		}
	}
}
