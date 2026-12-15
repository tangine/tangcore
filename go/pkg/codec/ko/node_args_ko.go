//ff:func feature=tango type=parser control=selection
//ff:what nodeArgsKo — read the {…} rule argument block of a 기준 clause (at most one, not empty)
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// nodeArgsKo reads the rule argument block captured in a 기준 clause
// (parseArgObjectKo). A clause takes at most one block, and an empty
// top-level {} is an error; no block yields no arguments.
func nodeArgsKo(blocks []tokKo, it scan.Item, path string) ([]ast.DoArg, error) {
	line := it.No
	switch len(blocks) {
	case 0:
		return nil, nil
	case 1:
		args, _, err := parseArgObjectKo(blocks[0].Text, line, it.Col+blocks[0].End, path)
		if err == nil && len(args) == 0 {
			err = errAtKo(path, line, diag.CodeArgBlock, "empty rule argument block {} (omit the block instead)")
		}
		return args, err
	default:
		return nil, errAtKo(path, line, diag.CodeArgBlock, "a 기준 clause takes at most one {…} rule argument block")
	}
}
