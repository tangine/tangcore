//ff:func feature=tangdown type=parser control=sequence
//ff:what doCondSplitKo — split a do statement body into its condition name/text and the rest (none for an unconditional do)
package ko

import "strings"

// doCondSplitKo splits a do statement body (verb already consumed) into the
// condition name, the condition text after it (면, 이/가 아니면, or a 확신 gate)
// and the rest (한 번만, the argument block, the function ref, …). The body has
// a condition only when it opens with a backtick name followed by non-blank
// text before the first 한 번만/'{'/backtick (doCondEndKo) and that name is not
// the alias half of a ref (`a`.`f`), or when nothing follows the name but text
// ending in 면 (a condition missing its function ref, e.g. '`X` 면' — split so
// the caller reports the missing ref instead of reading `X` as the function).
// A name followed by 해서 is the function of an unconditional do with an output
// block (`F` 해서 {…} 에 쓴다), never a condition. Otherwise the do is
// unconditional: node and cond are "" and rest is the whole
// body.
func doCondSplitKo(body string) (node, cond, rest string) {
	name, after, ok := takeBacktick(body)
	if !ok || strings.HasPrefix(after, ".") {
		return "", "", body
	}
	end := doCondEndKo(after)
	if end < 0 && strings.HasSuffix(strings.TrimSpace(after), "면") {
		return name, after, ""
	}
	if end < 0 || strings.TrimSpace(after[:end]) == "" || strings.HasPrefix(strings.TrimSpace(after), "해서") {
		return "", "", body
	}
	return name, after[:end], after[end:]
}
