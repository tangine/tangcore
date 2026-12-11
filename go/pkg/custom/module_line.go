//ff:func feature=custom type=parser control=iteration dimension=1
//ff:what moduleLine — go.mod 내용에서 module 지시문의 경로(따옴표·주석 제거). 없으면 빈 문자열
package custom

import (
	"strconv"
	"strings"
)

// moduleLine returns the path of the module directive of a go.mod, with
// a trailing // comment and quotes removed; "" when there is none.
func moduleLine(data []byte) string {
	for _, line := range strings.Split(string(data), "\n") {
		rest, ok := strings.CutPrefix(strings.TrimSpace(line), "module")
		if !ok || rest == "" || rest[0] != ' ' && rest[0] != '\t' {
			continue
		}
		rest, _, _ = strings.Cut(rest, "//")
		rest = strings.TrimSpace(rest)
		if s, err := strconv.Unquote(rest); err == nil {
			return s
		}
		return rest
	}
	return ""
}
