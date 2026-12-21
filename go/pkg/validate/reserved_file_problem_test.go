//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what TestReservedFileProblem — the helper file, _/. prefixes, _test, and _GOOS/_GOARCH suffixes are reserved; ordinary names (Hangul included) are not
package validate

import "testing"

func TestReservedFileProblem(t *testing.T) {
	for _, f := range []string{"tangdown_helpers.go", "_x.go", ".x.go", "order_test.go", "주문_test.go", "order_linux.go", "order_amd64.go", "order_linux_amd64.go", "a_b_windows.go"} {
		if reservedFileProblem(f) == "" {
			t.Errorf("%s: want reserved", f)
		}
	}
	for _, f := range []string{"order.go", "주문.go", "linux.go", "test.go", "order_x.go", "locale_pair-ko.go", "tangdown_helper.go"} {
		if why := reservedFileProblem(f); why != "" {
			t.Errorf("%s: %s", f, why)
		}
	}
}
