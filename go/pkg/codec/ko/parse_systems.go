//ff:func feature=tangdown type=parser control=iteration dimension=2
//ff:what parseSystems — parse flat judgments or ordered tick phases
package ko

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/codec/scan"
	"github.com/tangine/tangcore/go/pkg/diag"
	"regexp"
	"strconv"
)

var systemHead = regexp.MustCompile("^`([^`]+)` 시스템은 최대 ([0-9]+)틱 동안$")
var systemClaim = regexp.MustCompile("^`([^`]+)` 판정한다$")
var systemStop = regexp.MustCompile("^`([^`]+)` (?:이)?면 종료한다$")
var systemRun = regexp.MustCompile("^(?:`([^`]+)`\\.)?`([^`]+)` 시스템을 실행한다$")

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
		judgments, err := systemPhases(&s, it.Children, path)
		if err != nil {
			return nil, err
		}
		for _, ch := range judgments {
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

// systemPhases preserves the original flat body and normalizes the grouped form.
func systemPhases(s *ast.System, items []scan.Item, path string) ([]scan.Item, error) {
	var judgments []scan.Item
	phase := 0
	for _, block := range items {
		if block.Struck {
			continue
		}
		if block.Ordered && phase == 0 {
			phase = -1
		}
		if block.Ordered && phase == -1 {
			judgments = append(judgments, block)
			continue
		}
		next := map[string]int{"관측": 1, "판정": 2, "행동": 3, "종료판정": 4}[block.Text]
		if block.Ordered || phase < 0 || next <= phase || (next >= 3 && phase < 2) {
			return nil, errAtKo(path, block.No, diag.CodeUnknownStatement, "expected optional 관측, 판정, optional 행동 in that order")
		}
		phase = next
		if phase == 2 || phase == 4 {
			match := systemClaim
			if phase == 4 {
				match = systemStop
			}
			for _, step := range block.Children {
				if step.Struck {
					continue
				}
				if !match.MatchString(step.Text) {
					return nil, errAtKo(path, step.No, diag.CodeUnknownStatement, "invalid step in %s", block.Text)
				}
				judgments = append(judgments, step)
			}
			continue
		}
		var steps []ast.Exec
		for _, it := range block.Children {
			if it.Struck {
				continue
			}
			if !it.Ordered || len(it.Children) > 0 || systemRun.MatchString(it.Text) {
				return nil, errAtKo(path, it.No, diag.CodeUnknownStatement, "expected a numbered do statement in %s", block.Text)
			}
			e, err := bodyItemKo(it, block.Text, path)
			if err != nil {
				return nil, err
			}
			steps = append(steps, e)
		}
		if len(steps) == 0 {
			return nil, errAtKo(path, block.No, diag.CodeUnknownStatement, "empty %s phase", block.Text)
		}
		if phase == 1 {
			s.Observations = steps
		} else {
			s.Actions = steps
		}
	}
	return judgments, nil
}
