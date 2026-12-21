//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestMaskScanLines — fenced lines lose their text, a leading BOM is dropped, spans are kept, the input is not modified
package en

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/codec/scan"
)

func TestMaskScanLines(t *testing.T) {
	src := []byte("\uFEFF## tangdown:Subject\n```\n## tangdown:Rules\n```\ntext\n")
	lines := scan.ScanLines(src)
	got := maskScanLines(lines)
	want := []string{"## tangdown:Subject", "", "", "", "text"}
	for i, w := range want {
		if got[i].Text != w || got[i].Span != lines[i].Span {
			t.Errorf("line %d: got %q %+v, want %q %+v", i, got[i].Text, got[i].Span, w, lines[i].Span)
		}
	}
	if lines[2].Text != "## tangdown:Rules" {
		t.Fatal("input lines were modified")
	}
	if len(maskScanLines(nil)) != 0 {
		t.Fatal("expected no lines for nil input")
	}
}
