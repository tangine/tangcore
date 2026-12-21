//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what nameChainKo — read a backtick name or a dot-joined chain of them (`a`.`b`) at the start of s
package ko

import "strings"

// nameChainKo reads, at the start of s (s[0] is '`'), a backtick name and any
// further backtick names joined to it by a '.' with no blanks (`a`.`b`), as a
// tkNameKo token with the names in Parts. It returns the token, the bytes
// consumed, and false when the first name is never closed.
func nameChainKo(s string) (tokKo, int, bool) {
	n := quoteEndKo(s)
	if n < 0 {
		return tokKo{}, 0, false
	}
	t := tokKo{Kind: tkNameKo, Parts: []string{s[1 : n-1]}}
	for strings.HasPrefix(s[n:], ".`") {
		m := quoteEndKo(s[n+1:])
		if m < 0 {
			break
		}
		t.Parts = append(t.Parts, s[n+2:n+m])
		n += 1 + m
	}
	t.Text = s[:n]
	return t, n, true
}
