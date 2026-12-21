//ff:func feature=tangdown type=util control=sequence
//ff:what shopTree — test fixture: package shop (an English and a Korean document using each other's cases) referring to package bank, also as a do condition
package translatego

// shopTree returns the documents of two TANGDOWN packages, as writeTree takes
// them: shop/order.md (English) checks the Korean shop/payment.md's case and,
// through See `bank` from `../bank`, bank/account.md's case; shop/payment.md
// conditions its endpoint on order.md's case. Both also condition a do on
// bank's case directly (`bank`.`solvent`). The only Go package a See names
// is tangine's expression (the rules' host functions), so the tree generates
// once a go.mod requiring tangine sits above it.
func shopTree() map[string]string {
	return map[string]string{
		"shop/order.md": "# Orders\n\n" +
			"## tangdown:Subject\n- this document is `order` of `shop`\n\n" +
			"## tangdown:See\n- see `bank` from `../bank`\n- see `expression` from `tangstd/expression`\n\n" +
			"## tangdown:Rules\n- `eligible` uses `expression`.`IsTrue` with {value: true}\n\n" +
			"## tangdown:Cases\n" +
			"- in case of `can order`\n  1. `eligible` is a general rule\n  2. `no payment route` is an except rule checking `unfunded`\n  3. don't `eligible` when `no payment route`\n\n" +
			"- in case of `unfunded`\n  1. `eligible` is a general rule\n" +
			"  2. `solvent` is an except rule checking `bank`.`solvent`\n" +
			"  3. `paid` is an except rule checking `결제 가능`\n  4. don't `eligible` when `paid`\n  5. don't `eligible` when `solvent`\n\n" +
			"## tangdown:Provides\n" +
			"- provides `place order`\n" +
			"  1. do `reserve` when `can order`\n" +
			"  2. do `audit` when `bank`.`solvent`\n",
		"shop/payment.md": "# 결제\n\n" +
			"## tangdown:주제\n- 이 문서는 `shop` 의 `payment` 이다\n\n" +
			"## tangdown:참조\n- `expression` 은 `tangstd/expression` 에서 참조한다\n" +
			"- `bank` 은 `../bank` 에서 참조한다\n\n" +
			"## tangdown:규칙\n- `소액` 은 {value: 맥락[\"amount\"], target: 100} 을 기준으로 하는 `expression`.`IsLessThan` 쓰는 규칙이다\n\n" +
			"## tangdown:사안\n" +
			"- `결제 가능` 의 경우에\n" +
			"  1. `소액` 은 일반 규칙이다\n\n" +
			"## tangdown:업무\n" +
			"- `결제` 를 한다면\n" +
			"  1. `can order` 면 `charge` 한다\n" +
			"  2. `bank`.`solvent` 면 `refund` 한다\n",
		"bank/account.md": "# Account\n\n" +
			"## tangdown:Subject\n- this document is `account` of `bank`\n\n" +
			"## tangdown:See\n- see `expression` from `tangstd/expression`\n\n" +
			"## tangdown:Rules\n- `funded` uses `expression`.`IsGreaterThan` with {value: ctx[\"balance\"], target: 0}\n\n" +
			"## tangdown:Cases\n" +
			"- in case of `solvent`\n" +
			"  1. `funded` is a general rule\n",
	}
}
