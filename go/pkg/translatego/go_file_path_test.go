//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestGoFilePath — a document's Go file is its path with the extension replaced by .go
package translatego

import "testing"

func TestGoFilePath(t *testing.T) {
	for in, want := range map[string]string{
		"shop/order.md":   "shop/order.go",
		"/abs/결제.md":      "/abs/결제.go",
		"x/geulonly.geul": "x/geulonly.go",
		"x/order.v2.md":   "x/order.v2.go",
	} {
		if got := goFilePath(in); got != want {
			t.Errorf("goFilePath(%q) = %q, want %q", in, got, want)
		}
	}
}
