//ff:func feature=tangdown type=util control=sequence
//ff:what TestPackageReadErr — the directory's error, else the first unreadable document's problem, else nil
package registry

import (
	"errors"
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/diag"
)

func TestPackageReadErr(t *testing.T) {
	dirErr := errors.New("denied")
	if err := packageReadErr(&tangdownPackage{Err: dirErr}); err != dirErr {
		t.Fatalf("directory error: %v", err)
	}
	p := &tangdownPackage{Diags: diag.List{diag.Errorf(diag.CodePackageLoad, "lib/x.md", 0, "broken")}}
	if err := packageReadErr(p); err == nil || !strings.Contains(err.Error(), "broken") {
		t.Fatalf("document error: %v", err)
	}
	if err := packageReadErr(&tangdownPackage{}); err != nil {
		t.Fatalf("readable package: %v", err)
	}
}
