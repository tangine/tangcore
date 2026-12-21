//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what TestHelperNamesExport — every helper function writeSharedHelpers can emit is listed
package gen

import (
	"strings"
	"testing"
)

func TestHelperNamesExport(t *testing.T) {
	var w strings.Builder
	writeSharedHelpers(&w, genFlags{NeedsCaseHelper: true, Systems: true})
	out := w.String()
	names := HelperNames()
	for _, n := range names {
		if !strings.Contains(out, "func "+n+"(") {
			t.Errorf("HelperNames lists %q, which gen never emits", n)
		}
	}
	if got := strings.Count(out, "\nfunc ") + 1; got != len(names) {
		t.Errorf("gen emits %d helper funcs, HelperNames lists %d", got, len(names))
	}
}
