//ff:func feature=tangdown type=util control=sequence
//ff:what TestHelperNames — the eleven tangdown* helpers gen may emit
package validate

import "testing"

func TestHelperNames(t *testing.T) {
	got := helperNames()
	if len(got) != 2 || got[1] != "tangdownTickOption" || got[0] != "tangdownCaseVerdict" {
		t.Fatalf("got %v", got)
	}
}
