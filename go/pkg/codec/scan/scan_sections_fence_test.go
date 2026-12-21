//ff:func feature=tangdown type=parser control=sequence
//ff:what TestScanSectionsFence — tests ScanSections ignores fenced headers, keeps `#tag` lines, and records HeaderNo
package scan

import "testing"

func TestScanSectionsFence(t *testing.T) {
	src := "\ufeff## tangdown:주제\n- a\n#2 note\n- b\n```\n## tangdown:사안\n```\n## Notes\n## tangdown:사안\n- c\n"
	_, secs := ScanSections(ScanLines([]byte(src)))
	if len(secs) != 2 {
		t.Fatalf("got %d sections, want 2", len(secs))
	}
	if secs[0].Name != "주제" || secs[0].HeaderNo != 1 {
		t.Errorf("sec0 = %q@%d, want 주제@1 (BOM ignored)", secs[0].Name, secs[0].HeaderNo)
	}
	// `#2 note` and the fenced header do not close the section; `## Notes` does.
	if len(secs[0].Lines) != 6 {
		t.Errorf("sec0 has %d lines, want 6", len(secs[0].Lines))
	}
	if secs[1].Name != "사안" || secs[1].HeaderNo != 9 {
		t.Errorf("sec1 = %q@%d, want 사안@9", secs[1].Name, secs[1].HeaderNo)
	}
}
