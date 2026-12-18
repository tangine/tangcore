//ff:func feature=tango type=parser control=iteration dimension=2
//ff:what parseSystems — accept only ordered judgments and mandatory final stop conditions
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
	"regexp"
	"strconv"
)

var systemHead = regexp.MustCompile("^`([^`]+)` 시스템은 최대 ([0-9]+)틱 동안$")
var systemClaim = regexp.MustCompile("^`([^`]+)` 판정한다$")
var systemStop = regexp.MustCompile("^`([^`]+)` (?:이)?면 종료한다$")
var systemRun = regexp.MustCompile("^`([^`]+)` 시스템을 실행한다$")

func parseSystems(items []scan.Item, path string, header int) ([]ast.System, error) {
	var out []ast.System
	for _, it := range items {
		if it.Struck {
			continue
		}
		m := systemHead.FindStringSubmatch(it.Text)
		if it.Ordered || m == nil {
			return nil, errAtKo(path, it.No, diag.CodeUnknownStatement, "invalid system declaration or missing tick limit")
		}
		n, e := strconv.Atoi(m[2])
		if e != nil || n < 1 {
			return nil, errAtKo(path, it.No, diag.CodeUnknownStatement, "expected a positive tick limit")
		}
		s := ast.System{Name: m[1], MaxTicks: n, Line: it.No}
		for _, ch := range it.Children {
			if ch.Struck {
				continue
			}
			if !ch.Ordered || len(ch.Children) > 0 {
				return nil, errAtKo(path, ch.No, diag.CodeUnknownStatement, "expected a numbered system step")
			}
			if v := systemClaim.FindStringSubmatch(ch.Text); v != nil && len(s.Stops) == 0 {
				s.Cases = append(s.Cases, v[1])
				continue
			}
			if v := systemStop.FindStringSubmatch(ch.Text); v != nil {
				s.Stops = append(s.Stops, v[1])
				continue
			}
			return nil, errAtKo(path, ch.No, diag.CodeUnknownStatement, "only judgments followed by stop conditions are allowed")
		}
		if len(s.Cases) == 0 || len(s.Stops) == 0 {
			return nil, errAtKo(path, it.No, diag.CodeUnknownStatement, "system %q needs a judgment and a stop case", s.Name)
		}
		out = append(out, s)
	}
	if len(out) == 0 {
		return nil, errAtKo(path, header, diag.CodeUnknownStatement, "empty systems section")
	}
	return out, nil
}
