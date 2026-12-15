//ff:func feature=tango type=parser control=sequence
//ff:what renderQuantifierKo — render the list binding before a checking reference
package ko

import "github.com/toulminhq/tangocore/go/pkg/ast"

func renderQuantifierKo(q *ast.Iteration) string {
	if q == nil {
		return ""
	}
	prefix := "맥락[\"" + q.List + "\"] 의 "
	if q.Mode == "all" {
		return prefix + "모든 `" + q.Item + "` " + josaFor(q.Item, "이", "가") + " "
	}
	return prefix + "`" + q.Item + "` 중 하나라도 "
}
