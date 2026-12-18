package ko

import (
	"github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
	"regexp"
	"strconv"
)

var retentionKO = regexp.MustCompile(`^이전 *판정을 ([0-9]+)% 유지한다\.$`)
var boundKO = regexp.MustCompile(`^(최소|최대) ([0-9]+)%까지[.]?$`)
var rateKO = regexp.MustCompile(`^틱을 반복할 *수록 ([0-9]+)% (약화|강화|회복)한다\.$`)
var percentEdgeKO = compilePatternKo("N:attacker 면/이면 N:target 을/를? P:force 지지한다/반박한다")

func percentKO(s string, line int, path string) (float64, error) {
	return boundedPercentKO(s, line, path, 100)
}
func boundedPercentKO(s string, line int, path string, limit int) (float64, error) {
	n, e := strconv.Atoi(s)
	if e != nil || n < 0 || n > limit {
		return 0, errAtKo(path, line, diag.CodeNumber, "expected 0%% through %d%%", limit)
	}
	return float64(n) / 100, nil
}
func rateAnchorsKO(c *ast.Case, ci, sk, si int, it scan.Item, path string) ([]doc.Block, error) {
	var out []doc.Block
	if sk != 2 {
		return nil, noChildrenKo(it, path)
	}
	a := &c.Attacks[si]
	for _, x := range it.Children {
		if x.Struck {
			continue
		}
		m := rateKO.FindStringSubmatch(x.Text)
		if z := boundKO.FindStringSubmatch(x.Text); z != nil {
			m = []string{x.Text, z[2], z[1]}
		}
		if sk != 2 || x.Ordered || len(x.Children) != 0 || m == nil {
			return nil, errAtKo(path, x.No, diag.CodeSyntax, "expected a tick rate under a support or attack edge")
		}
		limit := 100
		if m[2] == "최대" {
			limit = 200
		}
		f, err := boundedPercentKO(m[1], x.No, path, limit)
		if err != nil {
			return nil, err
		}
		dst, slot := &a.Decay, 9
		if m[2] == "강화" {
			dst, slot = &a.Growth, 11
		}
		if m[2] == "약화" && a.Growth != nil || slot == 11 && a.Decay != nil {
			return nil, errAtKo(path, x.No, diag.CodeSyntax, "강화 and 약화 cannot share an edge")
		}
		if m[2] == "최소" {
			dst, slot = &a.Floor, 12
		}
		if m[2] == "최대" {
			dst, slot = &a.Ceiling, 13
		}
		if m[2] == "회복" {
			dst, slot = &a.Recovery, 10
		}
		if *dst != nil {
			return nil, errAtKo(path, x.No, diag.CodeSyntax, "duplicate %s", m[2])
		}
		*dst = &f
		out = append(out, doc.Block{Kind: doc.StmtBlock, Span: x.Span.Doc(), Ref: doc.StmtRef{Sec: toulmin.SectionCases, Path: []int{ci, slot, si}}})
	}
	base := 1.
	if a.Force != nil {
		base = *a.Force
	}
	if a.Floor != nil && (a.Decay == nil || *a.Floor > base) {
		return nil, errAtKo(path, it.No, diag.CodeSyntax, "최소 requires 약화 and cannot exceed the initial force")
	}
	if a.Ceiling != nil && (a.Growth == nil || *a.Ceiling < base) {
		return nil, errAtKo(path, it.No, diag.CodeSyntax, "최대 requires 강화 and cannot be below the initial force")
	}
	return out, nil
}
