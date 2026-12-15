//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestCheckNamesKo — invalid backtick names reported per item, recursing into children and skipping struck items
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

func TestCheckNamesKo(t *testing.T) {
	items := []scan.Item{
		{Text: "`좋은 이름` 은 필수다", No: 1, Children: []scan.Item{{Text: "`나쁜  이름` 은 필수다", No: 2}}},
		{Text: "`` 은 필수다", No: 3, Struck: true},
		{Text: "` 앞공백` 은 필수다", No: 4},
	}
	errs := checkNamesKo(items, "t.md")
	want := []string{
		`t.md:2: invalid name "나쁜  이름": consecutive spaces in name`,
		`t.md:4: invalid name " 앞공백": leading or trailing whitespace in name`,
	}
	if len(errs) != len(want) {
		t.Fatalf("got %v, want %v", errs, want)
	}
	for i, e := range errs {
		if e.Error() != want[i] {
			t.Errorf("errs[%d] = %q, want %q", i, e, want[i])
		}
	}
}
