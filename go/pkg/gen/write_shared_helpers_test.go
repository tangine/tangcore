//ff:func feature=tangdown type=codegen control=sequence
//ff:what TestWriteSharedHelpers — tangdownCaseVerdict only with NeedsCaseHelper
package gen

import (
	"strings"
	"testing"
)

func TestWriteSharedHelpers(t *testing.T) {
	var w strings.Builder
	writeSharedHelpers(&w, genFlags{NeedsTangdown: true, NeedsTime: true})
	if got := w.String(); got != "" {
		t.Errorf("no helper: %q", got)
	}
	w.Reset()
	writeSharedHelpers(&w, genFlags{NeedsCaseHelper: true})
	if got := w.String(); !strings.HasPrefix(got, "func tangdownCaseVerdict(") {
		t.Errorf("case helper: %q", got)
	}
}
