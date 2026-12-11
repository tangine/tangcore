//ff:func feature=tango type=codegen control=sequence
//ff:what TestWriteSharedHelpers — tangoCaseVerdict only with NeedsCaseHelper
package gen

import (
	"strings"
	"testing"
)

func TestWriteSharedHelpers(t *testing.T) {
	var w strings.Builder
	writeSharedHelpers(&w, genFlags{NeedsTango: true, NeedsTime: true})
	if got := w.String(); got != "" {
		t.Errorf("no helper: %q", got)
	}
	w.Reset()
	writeSharedHelpers(&w, genFlags{NeedsCaseHelper: true})
	if got := w.String(); !strings.HasPrefix(got, "func tangoCaseVerdict(") {
		t.Errorf("case helper: %q", got)
	}
}
