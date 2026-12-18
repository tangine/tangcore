//ff:func feature=tango type=util control=sequence
//ff:what TestHelperNames — the eleven tango* helpers gen may emit
package validate

import "testing"

func TestHelperNames(t *testing.T) {
	got := helperNames()
	if len(got) != 2 || got[1] != "tangoTickOption" || got[0] != "tangoCaseVerdict" {
		t.Fatalf("got %v", got)
	}
}
