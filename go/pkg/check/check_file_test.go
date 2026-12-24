//ff:func feature=check type=test control=sequence
//ff:what TestCheckFile — checkFile rejects a non-document file, reports parse diagnostics, and validates a Korean or English .md and a .geul
package check

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// TestCheckFile covers every branch of checkFile: a .txt is an error; a .md
// that does not parse gives its TGP diagnostics and no Funcs errors; a clean
// Korean .md gives nothing; an English .md with a duplicate node gives the
// TGV-002; a .geul with a validation error gives TGV errors and TGL warnings.
func TestCheckFile(t *testing.T) {
	dir := t.TempDir()

	txt := filepath.Join(dir, "x.txt")
	writeCheckFile(t, txt, "hi\n")
	if _, err := checkFile(txt); err == nil {
		t.Error("x.txt: want an error")
	}

	broken := filepath.Join(dir, "broken.md")
	writeCheckFile(t, broken, "# 깨짐\n\n## tangdown:주제\n- 이 문서는 `p` 의 `d` 이다\n\n## tangdown:사안\n이건 항목이 아니다\n")
	diags, err := checkFile(broken)
	if err != nil || len(diags) == 0 || !strings.HasPrefix(diags[0].Code, "TGP-") {
		t.Errorf("broken.md: %v, %v", diags, err)
	}

	ko := filepath.Join(dir, "ko.md")
	writeCheckFile(t, ko, "# 결제\n\n## tangdown:주제\n- 이 문서는 `shop` 의 `pay` 이다\n\n## tangdown:사안\n- `paid` 의 경우에\n  1. `카드` 는 일반 규칙이다\n")
	if diags, err := checkFile(ko); err != nil || len(diags) != 0 {
		t.Errorf("ko.md: %v, %v", diags, err)
	}

	en := filepath.Join(dir, "en.md")
	writeCheckFile(t, en, "# Pay\n\n## tangdown:Subject\n- this document is `pay` of `shop`\n\n## tangdown:Cases\n- in case of `can pay`\n  1. `has card` is a general rule\n  2. `has card` is a general rule\n")
	diags, err = checkFile(en)
	if err != nil || len(diags) != 1 || diags[0].Code != "TGV-002" || diags[0].Pos.Line != 9 {
		t.Errorf("en.md: %v, %v", diags, err)
	}

	reserved := filepath.Join(dir, "pay_test.md")
	writeCheckFile(t, reserved, "# 결제\n\n## tangdown:주제\n- 이 문서는 `shop` 의 `pay` 이다\n\n## tangdown:사안\n- `paid` 의 경우에\n  1. `카드` 는 일반 규칙이다\n")
	if diags, err := checkFile(reserved); err != nil || len(diags) != 1 || diags[0].Code != "TGV-038" {
		t.Errorf("pay_test.md: %v, %v", diags, err)
	}

	geul := filepath.Join(dir, "bad.geul")
	saveTangeul(t, geul, buildLintErrorDoc())
	diags, err = checkFile(geul)
	if err != nil || len(diags.Filter(diagnostic.LevelCheck)) == 0 || len(diags.Filter(diagnostic.LevelLint)) == 0 {
		t.Errorf("bad.geul: %v, %v", diags, err)
	}
}
