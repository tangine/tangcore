//ff:func feature=tangdown type=parser control=iteration dimension=2
//ff:what parseSystems — parse flat judgments or ordered tick phases
package parser

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
	"regexp"
	"strconv"
)

var systemHead = regexp.MustCompile("^System `([^`]+)` runs for at most ([0-9]+) ticks$")
var systemClaim = regexp.MustCompile("^judge `([^`]+)`$")
var systemStop = regexp.MustCompile("^stop if `([^`]+)`$")
var systemRun = regexp.MustCompile("^execute system (?:`([^`]+)`\\.)?`([^`]+)`$")

func parseSystems(items []item, path string, header int) ([]ast.System, error) {
	var out []ast.System
	for _, it := range items {
		if it.Struck {
			continue
		}
		m := systemHead.FindStringSubmatch(it.Text)
		if it.Ordered || m == nil {
			return nil, errAt(path, it.Line, diag.CodeUnknownStatement, "invalid system declaration or missing tick limit")
		}
		n, e := strconv.Atoi(m[2])
		if e != nil || n < 1 {
			return nil, errAt(path, it.Line, diag.CodeUnknownStatement, "expected a positive tick limit")
		}
		s := ast.System{Name: m[1], MaxTicks: n, Line: it.Line}
		judgments, err := systemPhases(&s, it.Children, path)
		if err != nil {
			return nil, err
		}
		for _, ch := range judgments {
			if ch.Struck {
				continue
			}
			if !ch.Ordered || len(ch.Children) > 0 {
				return nil, errAt(path, ch.Line, diag.CodeUnknownStatement, "expected a numbered system step")
			}
			if v := systemClaim.FindStringSubmatch(ch.Text); v != nil && len(s.Stops) == 0 {
				s.Cases = append(s.Cases, v[1])
				continue
			}
			if v := systemStop.FindStringSubmatch(ch.Text); v != nil {
				s.Stops = append(s.Stops, v[1])
				continue
			}
			return nil, errAt(path, ch.Line, diag.CodeUnknownStatement, "only judgments followed by stop conditions are allowed")
		}
		if len(s.Cases) == 0 || len(s.Stops) == 0 {
			return nil, errAt(path, it.Line, diag.CodeUnknownStatement, "system %q needs a judgment and a stop case", s.Name)
		}
		out = append(out, s)
	}
	if len(out) == 0 {
		return nil, errAt(path, header, diag.CodeUnknownStatement, "empty systems section")
	}
	return out, nil
}

// systemPhases preserves the original flat body and normalizes the grouped form.
func systemPhases(s *ast.System, items []item, path string) ([]item, error) {
	var judgments []item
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
		next := map[string]int{"Observe": 1, "Judge": 2, "Act": 3, "Stop": 4}[block.Text]
		if block.Ordered || phase < 0 || next <= phase || (next >= 3 && phase < 2) {
			return nil, errAt(path, block.Line, diag.CodeUnknownStatement, "expected optional Observe, Judge, optional Act in that order")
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
					return nil, errAt(path, step.Line, diag.CodeUnknownStatement, "invalid step in %s", block.Text)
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
				return nil, errAt(path, it.Line, diag.CodeUnknownStatement, "expected a numbered do statement in %s", block.Text)
			}
			e, err := parseBodyDo(it, block.Text, path)
			if err != nil {
				return nil, err
			}
			steps = append(steps, e)
		}
		if len(steps) == 0 {
			return nil, errAt(path, block.Line, diag.CodeUnknownStatement, "empty %s phase", block.Text)
		}
		if phase == 1 {
			s.Observations = steps
		} else {
			s.Actions = steps
		}
	}
	return judgments, nil
}
