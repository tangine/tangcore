//ff:func feature=tangdown type=parser control=sequence
//ff:what TestScanLinesBOM — tests ScanLines drops a leading BOM from line 1's Text but keeps it in the span
package scan

import "testing"

func TestScanLinesBOM(t *testing.T) {
	src := []byte("\ufeff## tangdown:주제\n\ufeffx\n")
	lines := ScanLines(src)
	if lines[0].Text != "## tangdown:주제" {
		t.Errorf("line1 Text = %q, want BOM dropped", lines[0].Text)
	}
	if lines[0].Span.Off != 0 || int(lines[0].Span.Len) != len("\ufeff## tangdown:주제\n") {
		t.Errorf("line1 span = %+v, want BOM kept in span", lines[0].Span)
	}
	if lines[1].Text != "\ufeffx" {
		t.Errorf("line2 Text = %q, want only a leading BOM stripped", lines[1].Text)
	}
	if err := VerifyCover(lines, len(src)); err != nil {
		t.Error(err)
	}
}
