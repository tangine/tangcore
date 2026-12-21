//ff:func feature=tangdown type=parser control=sequence
//ff:what renderLiteralKo — render a literal value, double-quoting it when the bare form would re-parse differently
package ko

// renderLiteralKo renders a definition or comparison literal value: verbatim
// when it re-parses unchanged, otherwise wrapped in double quotes
// (literalNeedsQuoteKo) — e.g. "하늘 을" stays one value instead of becoming
// `하늘 을 을 뜻한다`, which would re-encode as 하늘.
func renderLiteralKo(v string) string {
	if literalNeedsQuoteKo(v) {
		return `"` + v + `"`
	}
	return v
}
