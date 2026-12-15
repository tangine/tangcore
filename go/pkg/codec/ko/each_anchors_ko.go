//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what eachAnchorsKo — attach each binding to all actions under the header
package ko

import (
	"errors"
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
	"regexp"
)

var eachKo = regexp.MustCompile("^맥락\\[\"([^\"\\\\]+)\"\\] 의 (각|모든) `([^`]+)` 에 대하여$")

func eachAnchorsKo(ep *ast.Endpoint, ei int, ch scan.Item, path string, m []string) ([]doc.Block, error) {
	if err := errors.Join(orderedBodyKo(ch.Children, "각", path)...); err != nil {
		return nil, err
	}
	start, req := len(ep.Execs), len(ep.Requires)
	blocks, err := endpointBodyAnchorsKo(ep, ei, ch.Children, path)
	if err != nil {
		return nil, err
	}
	if start == len(ep.Execs) || req != len(ep.Requires) {
		return nil, errAtKo(path, ch.No, diag.CodeSyntax, "반복 본문에는 번호가 붙은 실행 문장이 필요합니다")
	}
	if m[3] == "judgments" {
		return nil, errAtKo(path, ch.No, diag.CodeArgBlock, "judgments is read-only")
	}
	loop := ast.Iteration{Mode: "each", List: m[1], Item: m[3], Line: ch.No}
	for i := start; i < len(ep.Execs); i++ {
		ep.Execs[i].Each = append([]ast.Iteration{loop}, ep.Execs[i].Each...)
	}
	return blocks, nil
}
