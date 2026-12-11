//ff:func feature=cli type=command control=iteration dimension=1
//ff:what TestLocalePairs — each fault written in the KO and the EN edition gives the same codes, the expected one among them, at the expected place in each source
package tangocli

import (
	"fmt"
	"path/filepath"
	"testing"
)

// TestLocalePairs checks every row of allLocalePairs: each edition, checked
// as the row says (checkLocaleSide), gives its codes (localeAt); KO and EN
// give the same set; want is in it (or the set is empty for want ""); and
// the first want diagnostic starts at koAt in the KO source and enAt in the
// EN one. The rule that the two editions differ only in language is this
// table: one fault, one code, in either.
func TestLocalePairs(t *testing.T) {
	root := t.TempDir()
	for i, r := range allLocalePairs() {
		dir := filepath.Join(root, fmt.Sprint(i))
		koCodes, koAt := localeAt(checkLocaleSide(t, filepath.Join(dir, "ko"), r, r.ko, r.koTree), r.want, filepath.Join(dir, "ko"), r.koTree != nil)
		if (r.want == "") != (koCodes == "") || koAt != r.koAt {
			t.Errorf("%s %s (ko): codes %q, %s at %q; want %s at %q", r.code, r.sub, koCodes, r.want, koAt, r.want, r.koAt)
		}
		if r.en == "" && r.enTree == nil {
			continue
		}
		enCodes, enAt := localeAt(checkLocaleSide(t, filepath.Join(dir, "en"), r, r.en, r.enTree), r.want, filepath.Join(dir, "en"), r.enTree != nil)
		if enCodes != koCodes || enAt != r.enAt {
			t.Errorf("%s %s (en): codes %q, %s at %q; want codes %q, %s at %q", r.code, r.sub, enCodes, r.want, enAt, koCodes, r.want, r.enAt)
		}
	}
}
