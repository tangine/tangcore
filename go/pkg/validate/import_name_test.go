//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestImportName — a See alias keeps its name unless goIdent makes it a Go keyword or predeclared identifier
package validate

import "testing"

func TestImportName(t *testing.T) {
	for alias, want := range map[string]string{
		"bank": "bank", "log": "log", "errors": "errors",
		"error": "errorpkg", "type": "typepkg", "min": "minpkg", "nil": "nilpkg", "Error": "errorpkg",
	} {
		if got := importName(alias); got != want {
			t.Errorf("importName(%q) = %q, want %q", alias, got, want)
		}
	}
}
