//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestParseDoOutputKo — attached/spaced 해서·에, multi-entry blocks, the retired form, and the missing-part errors
package ko

import (
	"reflect"
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestParseDoOutputKo checks that parseDoOutputKo reads 해서 {name: 맥락["k"], …} 에
// with 해서 and 에 attached or spaced, one or more entries with one- or
// two-level paths, and rejects a missing 해서, the retired '해서 맥락["k"] 에 이름 을'
// form (with a message naming the new form), a missing block, a malformed block,
// a missing 에, and extra text.
func TestParseDoOutputKo(t *testing.T) {
	one := []ast.DoOutput{{Key: "total", Name: "total"}}
	for _, in := range []string{
		" 해서 {total: 맥락[\"total\"]} 에 ",
		"해서{total:맥락[\"total\"]}에",
		" 해서 {total: 맥락[\"total\"]}에",
	} {
		got, err := parseDoOutputKo(in, 1, "t.md")
		zeroPosKo(&got)
		if err != nil || !reflect.DeepEqual(got, one) {
			t.Errorf("%q = %+v, %v", in, got, err)
		}
	}
	want := []ast.DoOutput{{Key: "mt", Name: "token"}, {Key: "user", Sub: "mt-hash", Name: "token-hash"}}
	got, err := parseDoOutputKo(" 해서 {token: 맥락[\"mt\"], token-hash: 맥락[\"user\"][\"mt-hash\"]} 에", 1, "t.md")
	zeroPosKo(&got)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("multi-entry output = %+v, %v", got, err)
	}
	_, err = parseDoOutputKo(" 해서 맥락[\"total\"] 에 total 을", 1, "t.md")
	if err == nil || !strings.Contains(err.Error(), "해서 {이름: 맥락[\"키\"]} 에 쓴다") {
		t.Errorf("retired form: %v", err)
	}
	for _, in := range []string{
		" {total: 맥락[\"total\"]} 에",
		" 해서 total 에",
		" 해서 {total: 맥락[\"total\"]}",
		" 해서 {total: 맥락[\"total\"]} 에 더",
		" 해서 {total: 맥락[\"total\"]} 을",
		" 해서 {} 에",
	} {
		if _, err := parseDoOutputKo(in, 1, "t.md"); err == nil {
			t.Errorf("%q: expected error", in)
		}
	}
}
