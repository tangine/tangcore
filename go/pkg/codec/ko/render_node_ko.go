//ff:func feature=tango type=parser control=selection
//ff:what renderNodeKo — render a node (`` `X` 은 [관형절들] [<fn>|`Y` 판정 쓰는] <역할> 규칙이다 ``)
package ko

import (
	"strconv"
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// renderNodeKo renders a case node in the adnominal canonical form: the subject,
// then the fixed-order modifiers — '<terms> [그리고 {…}] 을 기준으로 하는' (With, Args), '<names> 를 근거로
// 하는' (Grounds), '가중치 <float> 의' (Qualified), '실패를/검토를 보고하는' (Level) — joined by ", " when two or more,
// then the optional '<ref> 쓰는'/'<case-ref> 판정 쓰는' clause (an alias-qualified
// '`별칭`.`Y` 판정 쓰는' for a cross-document case), the role word, and 규칙이다.
// A rule argument without a surface form is an error. It inverts
// parseNodeKo/parseNodeModifiersKo.
func renderNodeKo(n ast.Node) (string, error) {
	role := "일반"
	switch n.Role {
	case ast.CounterRule:
		role = "반박"
	case ast.ExceptRule:
		role = "예외"
	}
	var mods []string
	with, err := renderWithKo(n.With, n.Args)
	if err != nil {
		return "", err
	}
	if with != "" {
		mods = append(mods, with)
	}
	if len(n.Grounds) > 0 {
		mods = append(mods, renderGroundsKo(n.Grounds))
	}
	if n.Qualified != nil {
		mods = append(mods, "가중치 "+strconv.FormatFloat(*n.Qualified, 'g', -1, 64)+" 의")
	}
	switch n.Level {
	case ast.LevelFail:
		mods = append(mods, "실패를 보고하는")
	case ast.LevelReview:
		mods = append(mods, "검토를 보고하는")
	}
	s := "`" + n.Name + "` " + josaFor(n.Name, "은", "는") + " "
	if len(mods) > 0 {
		s += strings.Join(mods, ", ") + " "
	}
	if n.Using != nil {
		s += renderRefKo(*n.Using) + " 쓰는 "
	} else if n.Checking != nil {
		s += renderQuantifierKo(n.Quantifier)
		s += renderRefKo(*n.Checking) + " 판정 쓰는 "
	}
	return s + role + " 규칙이다", nil
}
