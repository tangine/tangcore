//ff:func feature=check type=test control=iteration dimension=1
//ff:what judgmentOnlySource — a document source without its provides-body do statements, the part a .geul can hold
package check

import (
	"regexp"
	"strings"
)

// providesBodyItem matches a numbered body item line (`  N. ...`).
var providesBodyItem = regexp.MustCompile(`^\s+\d+\. `)

// judgmentOnlySource returns src (EN or KO surface) with every numbered item of
// the tangdown:Provides / tangdown:업무 section dropped except the requires
// declarations (`is required` / `필수다`). Those dropped items are the provides
// do statements, which the .geul stream cannot encode yet; what is left — the
// judgment part and require-only endpoints — round-trips through encode/decode.
// The fixtures keep their requires before their do statements, so the kept
// items stay numbered 1, 2, ….
func judgmentOnlySource(src []byte) []byte {
	lines := strings.SplitAfter(string(src), "\n")
	var b strings.Builder
	inProvides := false
	for _, line := range lines {
		if strings.HasPrefix(line, "## ") {
			head := strings.TrimSpace(line)
			inProvides = head == "## tangdown:Provides" || head == "## tangdown:업무"
		}
		body := strings.TrimRight(line, "\r\n")
		if inProvides && providesBodyItem.MatchString(body) && !strings.HasSuffix(body, "is required") && !strings.HasSuffix(body, "필수다") {
			continue
		}
		b.WriteString(line)
	}
	return []byte(b.String())
}
