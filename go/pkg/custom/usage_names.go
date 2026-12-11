//ff:func feature=custom type=rule control=selection
//ff:what usageNames — Usage를 toulmin.ParseUsage로 읽어 in·out 이름을. 오류면 그 문구, rule에 out:이 있으면 무효
package custom

import "github.com/toulminhq/toulmin/go/pkg/toulmin"

// usageNames reads the Usage s of an entry of kind with
// toulmin.ParseUsage and returns the in: and out: names in source order.
// The third result is "" when the Usage is valid, otherwise why: the
// ParseUsage error, or out: on a rule (a rule has no results).
func usageNames(s string, kind Kind) ([]string, []string, string) {
	u, err := toulmin.ParseUsage(s)
	switch {
	case err != nil:
		return nil, nil, err.Error()
	case kind == KindRule && len(u.Out) > 0:
		return nil, nil, "a rule has no out:"
	default:
		return paramNames(u.In), paramNames(u.Out), ""
	}
}
