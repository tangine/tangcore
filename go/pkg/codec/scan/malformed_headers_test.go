//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestMalformedHeaders — tests MalformedHeaders returns only unfenced malformed header lines
package scan

import "testing"

func TestMalformedHeaders(t *testing.T) {
	src := "## tango:주제\n- x\n##tango:사안\n```\n### tango:Fenced\n```\n## Tango:Cases\n"
	got := MalformedHeaders(ScanLines([]byte(src)))
	want := []int{3, 7}
	if len(got) != len(want) {
		t.Fatalf("MalformedHeaders = %d lines, want %d", len(got), len(want))
	}
	for i, ln := range got {
		if ln.No != want[i] {
			t.Errorf("line[%d].No = %d, want %d", i, ln.No, want[i])
		}
	}
}
