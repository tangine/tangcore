//ff:func feature=tangdown type=parser control=sequence
//ff:what TestScanSectionsCommonMark — 4-space-indented headers and one-line ```x``` follow the EN parser's CommonMark rules
package scan

import "testing"

func TestScanSectionsCommonMark(t *testing.T) {
	// A header indented four spaces is not a heading (indented code): it is
	// not a section and, as in the EN parser, it is a malformed tangdown header.
	lines := ScanLines([]byte("## tangdown:주제\n- a\n    ## tangdown:업무\n- b\n"))
	if _, secs := ScanSections(lines); len(secs) != 1 || len(secs[0].Lines) != 3 {
		t.Errorf("indented header opened a section: %+v", secs)
	}
	if bad := MalformedHeaders(lines); len(bad) != 1 || bad[0].No != 3 {
		t.Errorf("MalformedHeaders = %+v, want line 3", bad)
	}
	// A one-line ```x``` is inline code, not a fence: the next header is live.
	_, secs := ScanSections(ScanLines([]byte("## tangdown:주제\n```x```\n## tangdown:사안\n- c\n")))
	if len(secs) != 2 || secs[1].Name != "사안" {
		t.Errorf("inline ```x``` opened a fence: %+v", secs)
	}
	// A fence indented four spaces is not a fence either.
	_, secs = ScanSections(ScanLines([]byte("## tangdown:주제\n    ```\n## tangdown:사안\n")))
	if len(secs) != 2 {
		t.Errorf("indented ``` opened a fence: %+v", secs)
	}
	// A closing fence indented four spaces does not close the block.
	_, secs = ScanSections(ScanLines([]byte("```\n    ```\n## tangdown:주제\n```\n## tangdown:사안\n")))
	if len(secs) != 1 || secs[0].Name != "사안" {
		t.Errorf("indented closer closed the fence: %+v", secs)
	}
}
