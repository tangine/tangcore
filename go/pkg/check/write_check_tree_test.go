//ff:func feature=check type=test control=sequence
//ff:what writeCheckTree — test helper that writes a directory tree of TANGDOWN packages (one breaking a package rule, one clean, one nested with an error) and non-TANGDOWN files
package check

import (
	"path/filepath"
	"testing"
)

// writeCheckTree writes under a temporary root:
//
//   - orders/a.md, orders/b.md — Korean documents of package orders that both
//     declare case "paid" (TGV-030, a package rule, at b.md:7:3);
//   - billing/pay.md — a clean English document of package billing;
//   - billing/nested/refunds/r.md — a Korean document of package refunds with
//     a duplicate node (TGV-002 at r.md:9:6);
//   - README.md, notes/README.md, notes/x.txt — non-TANGDOWN files.
//
// It returns the root.
func writeCheckTree(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeCheckFile(t, filepath.Join(root, "orders", "a.md"), "# 주문 가\n\n## tangdown:주제\n- 이 문서는 `orders` 의 `a` 이다\n\n## tangdown:사안\n- `paid` 의 경우에\n  1. `카드` 는 일반 규칙이다\n")
	writeCheckFile(t, filepath.Join(root, "orders", "b.md"), "# 주문 나\n\n## tangdown:주제\n- 이 문서는 `orders` 의 `b` 이다\n\n## tangdown:사안\n- `paid` 의 경우에\n  1. `현금` 은 일반 규칙이다\n")
	writeCheckFile(t, filepath.Join(root, "billing", "pay.md"), "# Pay\n\n## tangdown:Subject\n- this document is `pay` of `billing`\n\n## tangdown:Cases\n- in case of `can pay`\n  1. `has card` is a general rule\n")
	writeCheckFile(t, filepath.Join(root, "billing", "nested", "refunds", "r.md"), "# 환불\n\n## tangdown:주제\n- 이 문서는 `refunds` 의 `r` 이다\n\n## tangdown:사안\n- `refundable` 의 경우에\n  1. `영수증` 은 일반 규칙이다\n  2. `영수증` 은 일반 규칙이다\n")
	writeCheckFile(t, filepath.Join(root, "README.md"), "# readme\n")
	writeCheckFile(t, filepath.Join(root, "notes", "README.md"), "# just notes\n")
	writeCheckFile(t, filepath.Join(root, "notes", "x.txt"), "hi\n")
	return root
}
