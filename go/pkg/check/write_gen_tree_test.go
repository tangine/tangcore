//ff:func feature=check type=test control=iteration dimension=1
//ff:what writeGenTree — lays out two TANGDOWN packages (shop in English and Korean, bank) with shop's host functions, optionally in a throwaway module
package check

import (
	"path/filepath"
	"testing"

	"github.com/tangine/tangcore/go/internal/demomod"
)

// writeGenTree writes, under a fresh temporary root, shop/order.md (English)
// checking the Korean shop/payment.md's case and, through See `bank` from
// `../bank`, bank/account.md's case, plus shop/host.go with the host
// functions of shop's dos. With module, root is also made the module demo
// (demomod.Write) building against this checkout, so the tree generates and
// builds; without it, bank has no Go import path. It returns root.
func writeGenTree(t *testing.T, module bool) string {
	t.Helper()
	root := t.TempDir()
	if module {
		repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
		if err != nil {
			t.Fatal(err)
		}
		if err := demomod.Write(root, "demo", repoRoot); err != nil {
			t.Fatal(err)
		}
	}
	for name, src := range map[string]string{
		"shop/order.md": "# Orders\n\n" +
			"## tangdown:Subject\n- this document is `order` of `shop`\n\n" +
			"## tangdown:See\n- see `bank` from `../bank`\n\n" +
			"## tangdown:Cases\n" +
			"- in case of `can order`\n" +
			"  1. `solvent` is a general rule checking `bank`.`solvent`\n" +
			"- in case of `payment confirmed`\n  1. `paid` is a general rule checking `결제 가능`\n\n" +
			"## tangdown:Provides\n" +
			"- provides `place order`\n" +
			"  1. do `reserve` when `can order`\n",
		"shop/payment.md": "# 결제\n\n" +
			"## tangdown:주제\n- 이 문서는 `shop` 의 `payment` 이다\n\n" +
			"## tangdown:참조\n- `expression` 은 `tangstd/expression` 에서 참조한다\n\n" +
			"## tangdown:규칙\n- `소액` 은 {value: 맥락[\"amount\"], target: 100} 을 기준으로 하는 `expression`.`IsLessThan` 쓰는 규칙이다\n\n" +
			"## tangdown:사안\n" +
			"- `결제 가능` 의 경우에\n" +
			"  1. `소액` 은 일반 규칙이다\n\n" +
			"## tangdown:업무\n" +
			"- `결제` 를 한다면\n" +
			"  1. `can order` 면 `charge` 한다\n",
		"bank/account.md": "# Account\n\n" +
			"## tangdown:Subject\n- this document is `account` of `bank`\n\n" +
			"## tangdown:See\n- see `expression` from `tangstd/expression`\n\n" +
			"## tangdown:Rules\n- `funded` uses `expression`.`IsGreaterThan` with {value: ctx[\"balance\"], target: 0}\n\n" +
			"## tangdown:Cases\n" +
			"- in case of `solvent`\n" +
			"  1. `funded` is a general rule\n",
		"shop/host.go": "package shop\n\n" +
			"import \"github.com/tangine/tangine/go/pkg/tangine\"\n\n" +
			"func reserve(ctx tangine.Context, backing tangine.Backing) error { return nil }\n\n" +
			"func charge(ctx tangine.Context, backing tangine.Backing) error { return nil }\n",
	} {
		writeCheckFile(t, filepath.Join(root, name), src)
	}
	return root
}
