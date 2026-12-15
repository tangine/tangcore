//ff:func feature=tango type=util control=sequence
//ff:what TestPackageReadErr — the directory's error, else the first unreadable document's problem, else nil
package registry

import (
	"errors"
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestPackageReadErr(t *testing.T) {
	dirErr := errors.New("denied")
	if err := packageReadErr(&tangoPackage{Err: dirErr}); err != dirErr {
		t.Fatalf("directory error: %v", err)
	}
	p := &tangoPackage{Diags: diag.List{diag.Errorf(diag.CodePackageLoad, "lib/x.md", 0, "broken")}}
	if err := packageReadErr(p); err == nil || !strings.Contains(err.Error(), "broken") {
		t.Fatalf("document error: %v", err)
	}
	if err := packageReadErr(&tangoPackage{}); err != nil {
		t.Fatalf("readable package: %v", err)
	}
}
