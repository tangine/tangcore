//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what TestCheckSubjectPackage — keyword, non-identifier, main and _ package names rejected, others accepted
package validate

import (
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestCheckSubjectPackage(t *testing.T) {
	for pkg, want := range map[string]string{
		"type":     "is a Go keyword",
		"":         "is not a Go identifier",
		"bank-api": "is not a Go identifier",
		"1st":      "is not a Go identifier",
		"main":     "cannot be a generated package",
		"_":        "cannot be a generated package",
		"order":    "",
		"출금":       "",
	} {
		errs := checkSubjectPackage(&ast.Document{Package: pkg, Subject: "doc"})
		if want == "" && len(errs) != 0 {
			t.Errorf("package %q: got %v", pkg, errs)
		}
		if want != "" && (len(errs) != 1 || !strings.Contains(errs[0].Error(), want)) {
			t.Errorf("package %q: got %v, want %q", pkg, errs, want)
		}
	}
}
