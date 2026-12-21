//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what TestBuildConstraintName — _GOOS, _GOARCH and _GOOS_GOARCH suffixes are build constraints; other names are not
package validate

import "testing"

// TestBuildConstraintName covers every branch of buildConstraintName.
func TestBuildConstraintName(t *testing.T) {
	cases := map[string]bool{
		"order":             false,
		"order_linux_amd64": true,
		"order_linux":       true,
		"order_amd64":       true,
		"order_test":        false,
	}
	for name, want := range cases {
		if got := buildConstraintName(name); got != want {
			t.Errorf("buildConstraintName(%q) = %v, want %v", name, got, want)
		}
	}
}
