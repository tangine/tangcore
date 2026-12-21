//ff:func feature=tangdown type=util control=sequence
//ff:what TestGoKeywords — all 25 Go keywords
package validate

import "testing"

func TestGoKeywords(t *testing.T) {
	got := goKeywords()
	if len(got) != 25 || got[0] != "break" || got[24] != "var" {
		t.Fatalf("got %v", got)
	}
}
