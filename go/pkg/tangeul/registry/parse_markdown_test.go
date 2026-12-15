//ff:func feature=tango type=parser control=sequence
//ff:what TestParseMarkdown — the Korean codec for a Korean header, the English parser otherwise, parse errors as diagnostics
package registry

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestParseMarkdown(t *testing.T) {
	d, err := parseMarkdown("k.md", []byte("## tango:주제\n- 이 문서는 `p` 의 `k` 이다\n\n## tango:사안\n- `x` 의 경우에\n  1. `카드` 는 일반 규칙이다\n"))
	if err != nil || d.Package != "p" || d.Subject != "k" || d.Path != "k.md" {
		t.Fatalf("ko: %+v, %v", d, err)
	}
	d, err = parseMarkdown("e.md", []byte("## tango:Subject\n- this document is `e` of `p`\n\n## tango:Cases\n- in case of `x`\n  1. `r` is a general rule\n"))
	if err != nil || d.Subject != "e" {
		t.Fatalf("en: %+v, %v", d, err)
	}
	_, err = parseMarkdown("k.md", []byte("## tango:주제\n- 이 문서는 `p` 의 `k` 이다\n"))
	if list, ok := diag.FromError(err); !ok || list[0].Code != diag.CodeRequiredSection {
		t.Fatalf("ko error: %v", err)
	}
}
